// Command mockupnp is a local development helper that emulates the two
// read-only WANCommonInterfaceConfig SOAP actions of the router. It is not
// required at runtime and is not embedded into the WanMeter binary.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const serviceType = "urn:schemas-upnp-org:service:WANCommonInterfaceConfig:1"

func main() {
	listen := flag.String("listen", "127.0.0.1:19000", "HTTP listen address for mock UPnP")
	rx := flag.Int64("rx", 3904000000, "initial GetTotalBytesReceived counter")
	tx := flag.Int64("tx", 1700000000, "initial GetTotalBytesSent counter")
	rateRx := flag.Int64("rate-rx", 0, "simulated download bytes per second")
	rateTx := flag.Int64("rate-tx", 0, "simulated upload bytes per second")
	flag.Parse()

	var received atomic.Int64
	var sent atomic.Int64
	received.Store(*rx)
	sent.Store(*tx)

	if *rateRx > 0 || *rateTx > 0 {
		go func() {
			t := time.NewTicker(time.Second)
			defer t.Stop()
			for range t.C {
				received.Add(*rateRx)
				sent.Add(*rateTx)
			}
		}()
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/rootDesc.xml", func(w http.ResponseWriter, r *http.Request) {
		base := "http://" + r.Host
		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		fmt.Fprintf(w, `<?xml version="1.0"?>
<root xmlns="urn:schemas-upnp-org:device-1-0">
  <specVersion><major>1</major><minor>0</minor></specVersion>
  <URLBase>%s</URLBase>
  <device>
    <deviceType>urn:schemas-upnp-org:device:InternetGatewayDevice:1</deviceType>
    <friendlyName>WanMeter Mock Router</friendlyName>
    <serviceList>
      <service>
        <serviceType>%s</serviceType>
        <serviceId>urn:upnp-org:serviceId:WANCommonIFC1</serviceId>
        <controlURL>/upnp/control/WANCommonIFC1</controlURL>
        <eventSubURL>/upnp/event/WANCommonIFC1</eventSubURL>
        <SCPDURL>/WANCommonIFC1.xml</SCPDURL>
      </service>
    </serviceList>
  </device>
</root>`, base, serviceType)
	})
	mux.HandleFunc("/upnp/control/WANCommonIFC1", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		action := strings.Trim(r.Header.Get("SOAPAction"), `"`)
		if idx := strings.LastIndex(action, "#"); idx >= 0 {
			action = action[idx+1:]
		}
		var field string
		var value int64
		switch action {
		case "GetTotalBytesReceived":
			field = "NewTotalBytesReceived"
			value = received.Load()
		case "GetTotalBytesSent":
			field = "NewTotalBytesSent"
			value = sent.Load()
		default:
			http.Error(w, "unsupported action (mock is read-only)", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
		fmt.Fprintf(w, `<?xml version="1.0"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
  <s:Body>
    <u:%sResponse xmlns:u="%s"><%s>%d</%s></u:%sResponse>
  </s:Body>
</s:Envelope>`, action, serviceType, field, value, field, action)
	})
	mux.HandleFunc("/bump", func(w http.ResponseWriter, r *http.Request) {
		if v, err := strconv.ParseInt(r.URL.Query().Get("rx"), 10, 64); err == nil && v != 0 {
			received.Add(v)
		}
		if v, err := strconv.ParseInt(r.URL.Query().Get("tx"), 10, 64); err == nil && v != 0 {
			sent.Add(v)
		}
		writeStatus(w, received.Load(), sent.Load())
	})
	mux.HandleFunc("/set", func(w http.ResponseWriter, r *http.Request) {
		if v, err := strconv.ParseInt(r.URL.Query().Get("rx"), 10, 64); err == nil && v >= 0 {
			received.Store(v)
		}
		if v, err := strconv.ParseInt(r.URL.Query().Get("tx"), 10, 64); err == nil && v >= 0 {
			sent.Store(v)
		}
		writeStatus(w, received.Load(), sent.Load())
	})
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		writeStatus(w, received.Load(), sent.Load())
	})
	log.Printf("mock UPnP router listening on http://%s/rootDesc.xml (rx=%d tx=%d)", *listen, *rx, *tx)
	srv := &http.Server{Addr: *listen, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func writeStatus(w http.ResponseWriter, rx, tx int64) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]int64{
		"received": rx,
		"sent":     tx,
		"total":    rx + tx,
	})
}
