package upnp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Options configures the read-only UPnP client.
type Options struct {
	SSDPTimeout    time.Duration
	HTTPTimeout    time.Duration
	DescriptionURL string
	ControlURL     string
	// HTTPClient is optional (used by tests); when nil a client with sensible
	// timeouts and redirect limits is created.
	HTTPClient *http.Client
}

// Client reads WAN counters through UPnP with cached control URL optimization,
// fallback description/control URL and rediscovery on failure.
type Client struct {
	ssdpTimeout    time.Duration
	httpTimeout    time.Duration
	descriptionURL string
	controlURL     string
	httpClient     *http.Client

	mu           sync.Mutex
	cachedURL    string
	lastFriendly string
}

// NewClient creates a UPnP client.
func NewClient(opts Options) (*Client, error) {
	if opts.SSDPTimeout <= 0 {
		opts.SSDPTimeout = 3 * time.Second
	}
	if opts.HTTPTimeout <= 0 {
		opts.HTTPTimeout = 5 * time.Second
	}
	if opts.DescriptionURL != "" {
		v, err := validateHTTPURL(strings.TrimSpace(opts.DescriptionURL))
		if err != nil {
			return nil, fmt.Errorf("invalid description URL: %w", err)
		}
		opts.DescriptionURL = v
	}
	if opts.ControlURL != "" {
		v, err := validateHTTPURL(strings.TrimSpace(opts.ControlURL))
		if err != nil {
			return nil, fmt.Errorf("invalid control URL: %w", err)
		}
		opts.ControlURL = v
	}
	httpClient := opts.HTTPClient
	if httpClient == nil {
		transport := &http.Transport{
			Proxy: nil, // LAN UPnP requests must not go through an environment proxy.
			DialContext: (&net.Dialer{
				Timeout:   opts.HTTPTimeout,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			ForceAttemptHTTP2:     false,
			MaxIdleConns:          4,
			IdleConnTimeout:       30 * time.Second,
			ResponseHeaderTimeout: opts.HTTPTimeout,
		}
		httpClient = &http.Client{
			Timeout:   opts.HTTPTimeout,
			Transport: transport,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 3 {
					return errors.New("too many redirects")
				}
				if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
					return errors.New("redirect scheme must be http or https")
				}
				return nil
			},
		}
	}
	return &Client{
		ssdpTimeout:    opts.SSDPTimeout,
		httpTimeout:    opts.HTTPTimeout,
		descriptionURL: opts.DescriptionURL,
		controlURL:     opts.ControlURL,
		httpClient:     httpClient,
	}, nil
}

// CachedControlURL returns the currently cached control URL (for diagnostics).
func (c *Client) CachedControlURL() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cachedURL
}

func (c *Client) getCached() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cachedURL
}

func (c *Client) setCached(u string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cachedURL = u
}

func (c *Client) clearCached(ifMatches string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if ifMatches == "" || c.cachedURL == ifMatches {
		c.cachedURL = ""
	}
}

// ReadCounters reads both download and upload counters. On any failure of a
// cached control URL it clears the cache and rediscovers on this attempt.
func (c *Client) ReadCounters(ctx context.Context) (Counter, error) {
	if err := ctx.Err(); err != nil {
		return Counter{}, err
	}
	var errs []string
	attempted := map[string]bool{}
	tryControl := func(controlURL string) (Counter, bool) {
		if controlURL == "" || attempted[controlURL] {
			return Counter{}, false
		}
		attempted[controlURL] = true
		cnt, err := c.readAtControlURL(ctx, controlURL)
		if err == nil {
			c.setCached(controlURL)
			return cnt, true
		}
		errs = append(errs, err.Error())
		c.clearCached(controlURL)
		return Counter{}, false
	}

	cached := c.getCached()
	if cached != "" {
		if cnt, ok := tryControl(cached); ok {
			return cnt, nil
		}
	}
	if ctx.Err() != nil {
		return Counter{}, ctx.Err()
	}
	if c.controlURL != "" {
		if cnt, ok := tryControl(c.controlURL); ok {
			return cnt, nil
		}
	}
	if ctx.Err() != nil {
		return Counter{}, ctx.Err()
	}

	var descURLs []string
	switch {
	case c.descriptionURL != "":
		descURLs = []string{c.descriptionURL}
	case c.controlURL == "":
		locs, err := Discover(ctx, c.ssdpTimeout)
		if err != nil {
			errs = append(errs, err.Error())
		} else {
			descURLs = locs
		}
	}
	for _, descURL := range descURLs {
		if ctx.Err() != nil {
			return Counter{}, ctx.Err()
		}
		info, err := c.FetchDescription(ctx, descURL)
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		if cnt, ok := tryControl(info.ControlURL); ok {
			return cnt, nil
		}
	}
	if len(errs) == 0 {
		errs = append(errs, "no UPnP control URL available")
	}
	if len(errs) > 4 {
		errs = errs[:4]
	}
	return Counter{}, fmt.Errorf("upnp counter read failed: %s", strings.Join(errs, "; "))
}

// FetchDescription downloads and parses a UPnP device description with a
// response size limit.
func (c *Client) FetchDescription(ctx context.Context, descriptionURL string) (DeviceInfo, error) {
	descURL, err := validateHTTPURL(strings.TrimSpace(descriptionURL))
	if err != nil {
		return DeviceInfo{}, fmt.Errorf("invalid description URL: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, descURL, nil)
	if err != nil {
		return DeviceInfo{}, err
	}
	req.Header.Set("Accept", "application/xml, text/xml")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return DeviceInfo{}, fmt.Errorf("fetch device description: %w", err)
	}
	defer resp.Body.Close()
	if err := checkHTTPStatus(resp, "device description"); err != nil {
		return DeviceInfo{}, err
	}
	data, err := readLimited(resp.Body, MaxDescriptionBytes)
	if err != nil {
		return DeviceInfo{}, fmt.Errorf("read device description: %w", err)
	}
	info, err := ParseDescription(data, descURL)
	if err != nil {
		return DeviceInfo{}, err
	}
	c.mu.Lock()
	c.lastFriendly = info.FriendlyName
	c.mu.Unlock()
	return info, nil
}

func (c *Client) readAtControlURL(ctx context.Context, controlURL string) (Counter, error) {
	received, err := c.callAction(ctx, controlURL, "GetTotalBytesReceived", "NewTotalBytesReceived")
	if err != nil {
		return Counter{}, err
	}
	sent, err := c.callAction(ctx, controlURL, "GetTotalBytesSent", "NewTotalBytesSent")
	if err != nil {
		return Counter{}, err
	}
	return Counter{Received: received, Sent: sent}, nil
}

func (c *Client) callAction(ctx context.Context, controlURL, action, field string) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	body, err := BuildSOAPRequest(action)
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, controlURL, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
	req.Header.Set("SOAPAction", `"`+ServiceType+`#`+action+`"`)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("SOAP %s: %w", action, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
		return 0, fmt.Errorf("SOAP %s returned HTTP %d: %s", action, resp.StatusCode, strings.TrimSpace(string(snippet)))
	}
	data, err := readLimited(resp.Body, MaxSOAPBytes)
	if err != nil {
		return 0, fmt.Errorf("SOAP %s: %w", action, err)
	}
	v, err := ParseCounterResponse(data, field)
	if err != nil {
		return 0, fmt.Errorf("SOAP %s: %w", action, err)
	}
	return v, nil
}

func readLimited(r io.Reader, max int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > max {
		return nil, fmt.Errorf("response exceeds %d bytes", max)
	}
	return data, nil
}

// ResolveControlURL exposes URL resolution for callers that already have a
// parsed URLBase and raw controlURL.
func ResolveControlURL(urlBase, rawControlURL, descriptionURL string) (string, error) {
	var base *url.URL
	var err error
	if strings.TrimSpace(urlBase) != "" {
		v, verr := validateHTTPURL(strings.TrimSpace(urlBase))
		if verr != nil {
			return "", verr
		}
		base, err = url.Parse(v)
		if err != nil {
			return "", err
		}
	} else if strings.TrimSpace(descriptionURL) != "" {
		v, verr := validateHTTPURL(strings.TrimSpace(descriptionURL))
		if verr != nil {
			return "", verr
		}
		base, err = url.Parse(v)
		if err != nil {
			return "", err
		}
	}
	return resolveReference(base, strings.TrimSpace(rawControlURL))
}
