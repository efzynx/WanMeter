package upnp

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const testDescription = `<?xml version="1.0"?>
<root xmlns="urn:schemas-upnp-org:device-1-0">
  <specVersion><major>1</major><minor>0</minor></specVersion>
  <URLBase>http://192.168.1.1:80/</URLBase>
  <device>
    <deviceType>urn:schemas-upnp-org:device:InternetGatewayDevice:1</deviceType>
    <friendlyName>ZTE Test Router</friendlyName>
    <deviceList>
      <device>
        <deviceType>urn:schemas-upnp-org:device:WANDevice:1</deviceType>
        <serviceList>
          <service>
            <serviceType>urn:schemas-upnp-org:service:WANCommonInterfaceConfig:1</serviceType>
            <serviceId>urn:upnp-org:serviceId:WANCommonIFC1</serviceId>
            <controlURL>ctl/IPConn</controlURL>
          </service>
        </serviceList>
      </device>
    </deviceList>
  </device>
</root>`

func TestParseDescriptionWithURLBase(t *testing.T) {
	info, err := ParseDescription([]byte(testDescription), "http://192.168.1.1/rootDesc.xml")
	if err != nil {
		t.Fatal(err)
	}
	if info.FriendlyName != "ZTE Test Router" {
		t.Errorf("friendlyName = %q", info.FriendlyName)
	}
	if info.ControlURL != "http://192.168.1.1:80/ctl/IPConn" {
		t.Errorf("controlURL = %q", info.ControlURL)
	}
	if info.URLBase != "http://192.168.1.1:80/" || info.RawControlURL != "ctl/IPConn" {
		t.Errorf("unexpected info %+v", info)
	}
	if info.ServiceType != ServiceType {
		t.Errorf("serviceType = %q", info.ServiceType)
	}
}

func TestParseDescriptionWithoutURLBase(t *testing.T) {
	desc := strings.Replace(testDescription, "<URLBase>http://192.168.1.1:80/</URLBase>", "", 1)
	info, err := ParseDescription([]byte(desc), "http://192.168.1.1/desc/rootDesc.xml")
	if err != nil {
		t.Fatal(err)
	}
	// Relative controlURL resolves against the description URL directory.
	if info.ControlURL != "http://192.168.1.1/desc/ctl/IPConn" {
		t.Errorf("controlURL = %q", info.ControlURL)
	}
	// Absolute path controlURL resolves against description origin.
	desc2 := strings.Replace(desc, "<controlURL>ctl/IPConn</controlURL>", "<controlURL>/upnp/control/WANCommonIFC1</controlURL>", 1)
	info2, err := ParseDescription([]byte(desc2), "http://192.168.1.1/desc/rootDesc.xml")
	if err != nil {
		t.Fatal(err)
	}
	if info2.ControlURL != "http://192.168.1.1/upnp/control/WANCommonIFC1" {
		t.Errorf("controlURL = %q", info2.ControlURL)
	}
}

func TestParseDescriptionErrors(t *testing.T) {
	if _, err := ParseDescription([]byte(`<root><device></device></root>`), "http://router/desc.xml"); err == nil {
		t.Error("expected missing service error")
	}
	badBase := strings.Replace(testDescription, "http://192.168.1.1:80/", "ftp://192.168.1.1/", 1)
	if _, err := ParseDescription([]byte(badBase), "http://router/desc.xml"); err == nil {
		t.Error("expected invalid URLBase error")
	}
	if _, err := ParseDescription([]byte(`not xml`), "http://router/desc.xml"); err == nil {
		t.Error("expected XML parse error")
	}
	absControl := strings.Replace(testDescription, "<controlURL>ctl/IPConn</controlURL>", "<controlURL>https://router.example/control</controlURL>", 1)
	info, err := ParseDescription([]byte(absControl), "http://router/desc.xml")
	if err != nil || info.ControlURL != "https://router.example/control" {
		t.Fatalf("absolute controlURL failed: %+v %v", info, err)
	}
}

func TestSOAPResponseParsing(t *testing.T) {
	valid := []byte(`<?xml version="1.0"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
  <s:Body>
    <u:GetTotalBytesReceivedResponse xmlns:u="urn:schemas-upnp-org:service:WANCommonInterfaceConfig:1">
      <NewTotalBytesReceived>3904000000</NewTotalBytesReceived>
    </u:GetTotalBytesReceivedResponse>
  </s:Body>
</s:Envelope>`)
	v, err := ParseCounterResponse(valid, "NewTotalBytesReceived")
	if err != nil || v != 3_904_000_000 {
		t.Fatalf("parse valid received = %d err=%v", v, err)
	}
	validSent := strings.Replace(string(valid), "GetTotalBytesReceivedResponse", "GetTotalBytesSentResponse", -1)
	validSent = strings.Replace(validSent, "NewTotalBytesReceived", "NewTotalBytesSent", -1)
	validSent = strings.Replace(validSent, "3904000000", "1700000000", 1)
	v, err = ParseCounterResponse([]byte(validSent), "NewTotalBytesSent")
	if err != nil || v != 1_700_000_000 {
		t.Fatalf("parse valid sent = %d err=%v", v, err)
	}

	badCases := []struct {
		name  string
		body  string
		field string
	}{
		{"malformed", `<Envelope><Body>`, "NewTotalBytesReceived"},
		{"missing field", `<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><u:Other/></s:Body></s:Envelope>`, "NewTotalBytesReceived"},
		{"non numeric", `<Envelope><Body><NewTotalBytesReceived>abc</NewTotalBytesReceived></Body></Envelope>`, "NewTotalBytesReceived"},
		{"negative", `<Envelope><Body><NewTotalBytesReceived>-5</NewTotalBytesReceived></Body></Envelope>`, "NewTotalBytesReceived"},
		{"empty value", `<Envelope><Body><NewTotalBytesReceived>  </NewTotalBytesReceived></Body></Envelope>`, "NewTotalBytesReceived"},
		{"wrong root", `<NotEnvelope><NewTotalBytesReceived>5</NewTotalBytesReceived></NotEnvelope>`, "NewTotalBytesReceived"},
		{"too large", `<Envelope><Body><NewTotalBytesReceived>99999999999999999999999</NewTotalBytesReceived></Body></Envelope>`, "NewTotalBytesReceived"},
		{"fault", `<Envelope><Body><Fault><faultstring>boom</faultstring></Fault></Body></Envelope>`, "NewTotalBytesReceived"},
		{"unsupported field", `<Envelope><Body><NewTotalBytesReceived>1</NewTotalBytesReceived></Body></Envelope>`, "NewOther"},
	}
	for _, tc := range badCases {
		if _, err := ParseCounterResponse([]byte(tc.body), tc.field); err == nil {
			t.Errorf("%s: expected error", tc.name)
		}
	}
}

func TestBuildSOAPRequestReadOnlyWhitelist(t *testing.T) {
	for _, action := range []string{"GetTotalBytesReceived", "GetTotalBytesSent"} {
		data, err := BuildSOAPRequest(action)
		if err != nil {
			t.Fatalf("%s: %v", action, err)
		}
		if !strings.Contains(string(data), action) || !strings.Contains(string(data), ServiceType) {
			t.Errorf("SOAP body missing action/service: %s", data)
		}
	}
	for _, forbidden := range []string{"AddPortMapping", "DeletePortMapping", "SetEnabledForInternet", "GetExternalIPAddress"} {
		if _, err := BuildSOAPRequest(forbidden); err == nil {
			t.Errorf("action %s must be rejected", forbidden)
		}
	}
}

type mockRouter struct {
	mu           sync.Mutex
	rx, tx       atomic.Int64
	oldFail      bool
	descControl  string
	hugeResponse bool
	actions      []string
	descRequests int
}

func newMockRouter(t *testing.T, rx, tx int64) (*mockRouter, *httptest.Server) {
	t.Helper()
	m := &mockRouter{descControl: "/upnp/control/WANCommonIFC1"}
	m.rx.Store(rx)
	m.tx.Store(tx)
	mux := http.NewServeMux()
	mux.HandleFunc("/rootDesc.xml", func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		control := m.descControl
		m.descRequests++
		m.mu.Unlock()
		w.Header().Set("Content-Type", "text/xml")
		fmt.Fprintf(w, `<root xmlns="urn:schemas-upnp-org:device-1-0">
  <URLBase>http://%s/</URLBase>
  <device>
    <deviceType>urn:schemas-upnp-org:device:InternetGatewayDevice:1</deviceType>
    <friendlyName>Mock ZTE</friendlyName>
    <serviceList>
      <service>
        <serviceType>%s</serviceType>
        <controlURL>%s</controlURL>
      </service>
    </serviceList>
  </device>
</root>`, r.Host, ServiceType, control)
	})
	soap := func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		huge := m.hugeResponse
		m.mu.Unlock()
		action := strings.Trim(r.Header.Get("SOAPAction"), `"`)
		if idx := strings.LastIndex(action, "#"); idx >= 0 {
			action = action[idx+1:]
		}
		m.mu.Lock()
		m.actions = append(m.actions, action)
		m.mu.Unlock()
		if huge {
			w.Header().Set("Content-Type", "text/xml")
			_, _ = w.Write([]byte("<Envelope>" + strings.Repeat("x", MaxSOAPBytes+100) + "</Envelope>"))
			return
		}
		var field string
		var value int64
		switch action {
		case "GetTotalBytesReceived":
			field, value = "NewTotalBytesReceived", m.rx.Load()
		case "GetTotalBytesSent":
			field, value = "NewTotalBytesSent", m.tx.Load()
		default:
			http.Error(w, "forbidden action in mock", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
		fmt.Fprintf(w, `<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><u:%sResponse xmlns:u="%s"><%s>%d</%s></u:%sResponse></s:Body></s:Envelope>`,
			action, ServiceType, field, value, field, action)
	}
	mux.HandleFunc("/upnp/control/WANCommonIFC1", func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		fail := m.oldFail
		m.mu.Unlock()
		if fail {
			http.Error(w, "old control endpoint disabled", http.StatusInternalServerError)
			return
		}
		soap(w, r)
	})
	mux.HandleFunc("/new/control", soap)
	mux.HandleFunc("/huge/control", func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		m.hugeResponse = true
		m.mu.Unlock()
		soap(w, r)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return m, srv
}

func TestClientDescriptionFallbackAndCacheInvalidation(t *testing.T) {
	m, srv := newMockRouter(t, 3_904_000_000, 1_700_000_000)
	client, err := NewClient(Options{
		DescriptionURL: srv.URL + "/rootDesc.xml",
		HTTPTimeout:    2 * time.Second,
		SSDPTimeout:    200 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	cnt, err := client.ReadCounters(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if cnt.Received != 3_904_000_000 || cnt.Sent != 1_700_000_000 {
		t.Fatalf("unexpected counters %+v", cnt)
	}
	wantControl := srv.URL + "/upnp/control/WANCommonIFC1"
	if got := client.CachedControlURL(); got != wantControl {
		t.Fatalf("cached URL = %q, want %q", got, wantControl)
	}
	m.mu.Lock()
	actions := append([]string(nil), m.actions...)
	m.mu.Unlock()
	if len(actions) != 2 || actions[0] != "GetTotalBytesReceived" || actions[1] != "GetTotalBytesSent" {
		t.Fatalf("unexpected SOAP actions: %v", actions)
	}

	// Old control URL starts failing and description points to a new URL.
	m.rx.Store(3_905_000_000)
	m.mu.Lock()
	m.oldFail = true
	m.descControl = "/new/control"
	m.mu.Unlock()
	cnt, err = client.ReadCounters(context.Background())
	if err != nil {
		t.Fatalf("rediscovery failed: %v", err)
	}
	if cnt.Received != 3_905_000_000 || cnt.Sent != 1_700_000_000 {
		t.Fatalf("unexpected counters after rediscovery %+v", cnt)
	}
	if got := client.CachedControlURL(); got != srv.URL+"/new/control" {
		t.Fatalf("cached URL after rediscovery = %q", got)
	}
	m.mu.Lock()
	descReqs := m.descRequests
	m.mu.Unlock()
	if descReqs < 2 {
		t.Fatalf("expected description to be fetched again, got %d requests", descReqs)
	}
}

func TestClientExplicitControlURLFallback(t *testing.T) {
	_, srv := newMockRouter(t, 12345, 6789)
	client, err := NewClient(Options{
		ControlURL:  srv.URL + "/upnp/control/WANCommonIFC1",
		HTTPTimeout: 2 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	cnt, err := client.ReadCounters(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if cnt.Received != 12345 || cnt.Sent != 6789 {
		t.Fatalf("unexpected counters %+v", cnt)
	}
}

func TestClientBadControlURLFallsBackToDescription(t *testing.T) {
	_, srv := newMockRouter(t, 500, 600)
	client, err := NewClient(Options{
		ControlURL:     srv.URL + "/bad/control",
		DescriptionURL: srv.URL + "/rootDesc.xml",
		HTTPTimeout:    2 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	cnt, err := client.ReadCounters(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if cnt.Received != 500 || cnt.Sent != 600 {
		t.Fatalf("unexpected counters %+v", cnt)
	}
}

func TestClientRejectsOversizedSOAPResponse(t *testing.T) {
	_, srv := newMockRouter(t, 1, 2)
	client, err := NewClient(Options{
		ControlURL:  srv.URL + "/huge/control",
		HTTPTimeout: 2 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.ReadCounters(context.Background()); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("expected size limit error, got %v", err)
	}
}

func TestClientHTTPTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(500 * time.Millisecond):
		case <-r.Context().Done():
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	client, err := NewClient(Options{ControlURL: srv.URL, HTTPTimeout: 50 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, err = client.ReadCounters(context.Background())
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if time.Since(start) > 400*time.Millisecond {
		t.Fatalf("timeout took too long: %s", time.Since(start))
	}
}

func TestNewClientRejectsInvalidFallbackURLs(t *testing.T) {
	if _, err := NewClient(Options{ControlURL: "ftp://router/control"}); err == nil {
		t.Error("expected ftp control URL rejection")
	}
	if _, err := NewClient(Options{DescriptionURL: "file:///etc/passwd"}); err == nil {
		t.Error("expected file description URL rejection")
	}
}

func TestParseSSDPLocation(t *testing.T) {
	valid := "HTTP/1.1 200 OK\r\nCACHE-CONTROL: max-age=120\r\nLOCATION: http://192.168.1.1:1900/rootDesc.xml\r\nST: urn:schemas-upnp-org:device:InternetGatewayDevice:1\r\n\r\n"
	loc, err := parseSSDPLocation([]byte(valid))
	if err != nil || loc != "http://192.168.1.1:1900/rootDesc.xml" {
		t.Fatalf("parse location = %q err=%v", loc, err)
	}
	if _, err := parseSSDPLocation([]byte("HTTP/1.1 404 Not Found\r\nLOCATION: http://x/y\r\n\r\n")); err == nil {
		t.Error("expected non-200 error")
	}
	if _, err := parseSSDPLocation([]byte("HTTP/1.1 200 OK\r\nST: x\r\n\r\n")); err == nil {
		t.Error("expected missing LOCATION error")
	}
	if _, err := parseSSDPLocation([]byte("HTTP/1.1 200 OK\r\nLOCATION: ftp://x/y\r\n\r\n")); err == nil {
		t.Error("expected invalid scheme error")
	}
}
