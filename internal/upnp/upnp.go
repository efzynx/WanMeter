// Package upnp implements read-only UPnP discovery and WAN counter reads for
// the WANCommonInterfaceConfig service. It never calls mutating actions such
// as AddPortMapping or DeletePortMapping.
package upnp

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	ServiceType = "urn:schemas-upnp-org:service:WANCommonInterfaceConfig:1"
	serviceBase = "urn:schemas-upnp-org:service:WANCommonInterfaceConfig:"

	MaxDescriptionBytes = 1 << 20 // 1 MiB
	MaxSOAPBytes        = 64 << 10
)

// Counter is a raw WAN counter reading in bytes.
type Counter struct {
	Received int64
	Sent     int64
}

// DeviceInfo is the subset of a UPnP device description needed by WanMeter.
type DeviceInfo struct {
	FriendlyName   string
	DeviceType     string
	ServiceType    string
	ControlURL     string
	RawControlURL  string
	URLBase        string
	DescriptionURL string
}

// ControlURLFor resolves the effective control URL from fallback options.
// A configured explicit control URL wins over a description URL.
func ControlURLFor(controlURL, descriptionURL string) (string, error) {
	if strings.TrimSpace(controlURL) != "" {
		return validateHTTPURL(strings.TrimSpace(controlURL))
	}
	if strings.TrimSpace(descriptionURL) != "" {
		return validateHTTPURL(strings.TrimSpace(descriptionURL))
	}
	return "", nil
}

func validateHTTPURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errors.New("URL scheme must be http or https")
	}
	if u.Host == "" {
		return "", errors.New("URL host is required")
	}
	return u.String(), nil
}

type rootDescription struct {
	XMLName xml.Name      `xml:"root"`
	URLBase string        `xml:"URLBase"`
	Device  deviceElement `xml:"device"`
}

type deviceElement struct {
	DeviceType   string           `xml:"deviceType"`
	FriendlyName string           `xml:"friendlyName"`
	ServiceList  []serviceElement `xml:"serviceList>service"`
	DeviceList   []deviceElement  `xml:"deviceList>device"`
}

type serviceElement struct {
	ServiceType string `xml:"serviceType"`
	ServiceID   string `xml:"serviceId"`
	ControlURL  string `xml:"controlURL"`
	ScpdURL     string `xml:"SCPDURL"`
	EventSubURL string `xml:"eventSubURL"`
}

// ParseDescription parses a UPnP device description and locates the
// WANCommonInterfaceConfig service control URL. URLBase is optional and
// relative control URLs are resolved against URLBase or the description URL.
func ParseDescription(data []byte, descriptionURL string) (DeviceInfo, error) {
	descriptionURL = strings.TrimSpace(descriptionURL)
	var root rootDescription
	if err := xml.Unmarshal(data, &root); err != nil {
		return DeviceInfo{}, fmt.Errorf("parse device description: %w", err)
	}
	base := strings.TrimSpace(root.URLBase)
	var baseURL *url.URL
	if base != "" {
		validated, err := validateHTTPURL(base)
		if err != nil {
			return DeviceInfo{}, fmt.Errorf("invalid URLBase: %w", err)
		}
		baseURL, _ = url.Parse(validated)
	} else if descriptionURL != "" {
		validated, err := validateHTTPURL(descriptionURL)
		if err != nil {
			return DeviceInfo{}, fmt.Errorf("invalid description URL: %w", err)
		}
		baseURL, _ = url.Parse(validated)
	}

	var found *serviceElement
	var owner *deviceElement
	walkDevices(&root.Device, func(d *deviceElement) bool {
		for i := range d.ServiceList {
			st := strings.TrimSpace(d.ServiceList[i].ServiceType)
			if st == ServiceType {
				found = &d.ServiceList[i]
				owner = d
				return false
			}
		}
		return true
	})
	if found == nil {
		// Accept another version of the same service as a pragmatic fallback.
		walkDevices(&root.Device, func(d *deviceElement) bool {
			for i := range d.ServiceList {
				st := strings.TrimSpace(d.ServiceList[i].ServiceType)
				if strings.HasPrefix(st, serviceBase) {
					found = &d.ServiceList[i]
					owner = d
					return false
				}
			}
			return true
		})
	}
	if found == nil {
		return DeviceInfo{}, fmt.Errorf("service %s not found in device description", ServiceType)
	}
	rawControl := strings.TrimSpace(found.ControlURL)
	if rawControl == "" {
		return DeviceInfo{}, errors.New("service controlURL is empty")
	}
	effective, err := resolveReference(baseURL, rawControl)
	if err != nil {
		return DeviceInfo{}, fmt.Errorf("resolve controlURL: %w", err)
	}
	info := DeviceInfo{
		DeviceType:     strings.TrimSpace(root.Device.DeviceType),
		FriendlyName:   strings.TrimSpace(owner.FriendlyName),
		ServiceType:    strings.TrimSpace(found.ServiceType),
		ControlURL:     effective,
		RawControlURL:  rawControl,
		URLBase:        base,
		DescriptionURL: descriptionURL,
	}
	if info.FriendlyName == "" {
		info.FriendlyName = strings.TrimSpace(root.Device.FriendlyName)
	}
	return info, nil
}

func walkDevices(d *deviceElement, fn func(*deviceElement) bool) bool {
	if d == nil {
		return true
	}
	if !fn(d) {
		return false
	}
	for i := range d.DeviceList {
		if !walkDevices(&d.DeviceList[i], fn) {
			return false
		}
	}
	return true
}

func resolveReference(base *url.URL, raw string) (string, error) {
	ref, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if ref.IsAbs() {
		return validateHTTPURL(ref.String())
	}
	if base == nil {
		return "", errors.New("relative controlURL without URLBase or description URL")
	}
	resolved := base.ResolveReference(ref)
	return validateHTTPURL(resolved.String())
}

// ParseCounterResponse extracts NewTotalBytesReceived or NewTotalBytesSent
// from a SOAP response body. Invalid XML, missing fields, faults and negative
// or oversized values are rejected.
func ParseCounterResponse(body []byte, field string) (int64, error) {
	if field != "NewTotalBytesReceived" && field != "NewTotalBytesSent" {
		return 0, fmt.Errorf("unsupported SOAP field %q", field)
	}
	dec := xml.NewDecoder(bytes.NewReader(body))
	dec.Strict = true
	var (
		rootSeen  bool
		found     bool
		rawValue  string
		upnpErr   string
		soapFault string
	)
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0, fmt.Errorf("invalid SOAP XML: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			local := t.Name.Local
			if !rootSeen {
				rootSeen = true
				if local != "Envelope" {
					return 0, fmt.Errorf("unexpected SOAP root element %q", local)
				}
			}
			switch local {
			case field:
				if found {
					return 0, fmt.Errorf("duplicate SOAP field %s", field)
				}
				var s string
				if err := dec.DecodeElement(&s, &t); err != nil {
					return 0, fmt.Errorf("decode SOAP field %s: %w", field, err)
				}
				rawValue = strings.TrimSpace(s)
				found = true
			case "errorCode":
				var s string
				_ = dec.DecodeElement(&s, &t)
				upnpErr = strings.TrimSpace(s)
			case "faultstring":
				var s string
				_ = dec.DecodeElement(&s, &t)
				soapFault = strings.TrimSpace(s)
			}
		}
	}
	if !rootSeen {
		return 0, errors.New("empty SOAP response")
	}
	if !found {
		if upnpErr != "" || soapFault != "" {
			return 0, fmt.Errorf("SOAP fault: %s %s", upnpErr, soapFault)
		}
		return 0, fmt.Errorf("SOAP response missing %s", field)
	}
	if rawValue == "" {
		return 0, fmt.Errorf("SOAP field %s is empty", field)
	}
	var v uint64
	for _, r := range rawValue {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("SOAP field %s is not a non-negative integer", field)
		}
		if v > (1<<63-1)/10 {
			return 0, fmt.Errorf("SOAP field %s is too large", field)
		}
		v = v*10 + uint64(r-'0')
		if v > 1<<63-1 {
			return 0, fmt.Errorf("SOAP field %s is too large", field)
		}
	}
	return int64(v), nil
}

// BuildSOAPRequest builds a SOAP envelope for one of the two read-only counter
// actions. Any other action is rejected.
func BuildSOAPRequest(action string) ([]byte, error) {
	var field string
	switch action {
	case "GetTotalBytesReceived":
		field = "NewTotalBytesReceived"
	case "GetTotalBytesSent":
		field = "NewTotalBytesSent"
	default:
		return nil, fmt.Errorf("UPnP action %q is not allowed: WanMeter is read-only", action)
	}
	_ = field
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="utf-8"?>`)
	b.WriteString(`<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">`)
	b.WriteString(`<s:Body><u:`)
	b.WriteString(action)
	b.WriteString(` xmlns:u="`)
	b.WriteString(ServiceType)
	b.WriteString(`"/>`)
	b.WriteString(`</s:Body></s:Envelope>`)
	return []byte(b.String()), nil
}

func checkHTTPStatus(resp *http.Response, what string) error {
	if resp.StatusCode == http.StatusOK {
		return nil
	}
	// Read a small snippet for diagnostics, never include headers.
	snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
	return fmt.Errorf("%s returned HTTP %d: %s", what, resp.StatusCode, strings.TrimSpace(string(snippet)))
}
