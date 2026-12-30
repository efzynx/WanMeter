package upnp

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

const (
	ssdpAddr = "239.255.255.250:1900"
	stIGDv2  = "urn:schemas-upnp-org:device:InternetGatewayDevice:2"
	stIGDv1  = "urn:schemas-upnp-org:device:InternetGatewayDevice:1"
)

func buildMSearch(st string) []byte {
	return []byte("M-SEARCH * HTTP/1.1\r\n" +
		"HOST: " + ssdpAddr + "\r\n" +
		"MAN: \"ssdp:discover\"\r\n" +
		"MX: 2\r\n" +
		"ST: " + st + "\r\n" +
		"USER-AGENT: WanMeter/1.0 UPnP/1.1\r\n\r\n")
}

// parseSSDPLocation validates an SSDP response and extracts the LOCATION URL.
func parseSSDPLocation(data []byte) (string, error) {
	s := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(s, "\n")
	if len(lines) == 0 || !strings.HasPrefix(strings.ToUpper(strings.TrimSpace(lines[0])), "HTTP/1.1 200") {
		return "", errors.New("not an SSDP 200 response")
	}
	for _, line := range lines[1:] {
		idx := strings.IndexByte(line, ':')
		if idx <= 0 {
			continue
		}
		key := strings.ToUpper(strings.TrimSpace(line[:idx]))
		if key == "LOCATION" {
			loc := strings.TrimSpace(line[idx+1:])
			if loc == "" {
				return "", errors.New("empty SSDP LOCATION")
			}
			return validateHTTPURL(loc)
		}
	}
	return "", errors.New("SSDP response has no LOCATION header")
}

// Discover sends SSDP M-SEARCH for InternetGatewayDevice v2 first and v1 as
// fallback within the overall timeout, returning unique description URLs.
func Discover(ctx context.Context, timeout time.Duration) ([]string, error) {
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	conn, err := net.ListenPacket("udp4", "0.0.0.0:0")
	if err != nil {
		return nil, fmt.Errorf("open SSDP socket: %w", err)
	}
	defer conn.Close()

	deadline := time.Now().Add(timeout)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	if !time.Now().Before(deadline) {
		return nil, context.DeadlineExceeded
	}
	dst, err := net.ResolveUDPAddr("udp4", ssdpAddr)
	if err != nil {
		return nil, err
	}
	send := func(st string) error {
		_, err := conn.WriteTo(buildMSearch(st), dst)
		return err
	}

	seen := map[string]bool{}
	var locations []string
	// Give v2 half of the window, then v1 for the remainder.
	v2Deadline := time.Now().Add(timeout / 2)
	if v2Deadline.After(deadline) {
		v2Deadline = deadline
	}
	if err := send(stIGDv2); err == nil {
		readUntil(conn, v2Deadline, seen, &locations)
	}
	// Stop early if context canceled.
	if err := ctx.Err(); err != nil {
		return locations, err
	}
	if time.Now().Before(deadline) {
		if err := send(stIGDv1); err == nil {
			readUntil(conn, deadline, seen, &locations)
		}
	}
	if len(locations) == 0 {
		return nil, errors.New("SSDP discovery found no UPnP internet gateway")
	}
	return locations, nil
}

func readUntil(conn net.PacketConn, deadline time.Time, seen map[string]bool, locations *[]string) {
	buf := make([]byte, 8192)
	for {
		_ = conn.SetReadDeadline(deadline)
		n, _, err := conn.ReadFrom(buf)
		if err != nil {
			return
		}
		loc, err := parseSSDPLocation(buf[:n])
		if err != nil {
			continue
		}
		if !seen[loc] {
			seen[loc] = true
			*locations = append(*locations, loc)
		}
		if !time.Now().Before(deadline) {
			return
		}
	}
}
