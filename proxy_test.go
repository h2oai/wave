// Copyright 2020 H2O.ai, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package wave

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func proxyTransport(t *testing.T) *http.Transport {
	t.Helper()
	p := newProxy(nil, 1<<20, 1<<20)
	tr, ok := p.client.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("proxy client must use its own guarded *http.Transport, got %T", p.client.Transport)
	}
	return tr
}

// dialUDP runs the transport's dialer with UDP: connecting a UDP socket sends no
// packets, so these tests stay offline even if the guard is broken.
func dialUDP(tr *http.Transport, address string) error {
	c, err := tr.DialContext(context.Background(), "udp", address)
	if c != nil {
		c.Close()
	}
	return err
}

func isProxyRefusal(err error) bool {
	return err != nil && strings.Contains(err.Error(), "proxy request refused")
}

func TestProxyRefusesInternalDestinations(t *testing.T) {
	tr := proxyTransport(t)
	for _, addr := range []string{
		"169.254.169.254:80", "[fe80::1]:80",
		"10.0.0.1:80", "172.16.0.1:80", "192.168.1.1:443", "[fd00:ec2::254]:80",
		"100.100.100.200:80", "0.0.0.0:80", "[::]:80", "224.0.0.1:80",
		"[::ffff:169.254.169.254]:80",
		"[64:ff9b::a9fe:a9fe]:80", "[2002:a00:1::]:80", "192.0.0.192:80",
	} {
		if err := dialUDP(tr, addr); !isProxyRefusal(err) {
			t.Errorf("%s: expected proxy refusal, got %v", addr, err)
		}
	}
}

func TestProxyAllowsLoopbackAndPublic(t *testing.T) {
	tr := proxyTransport(t)
	for _, addr := range []string{"127.0.0.1:10100", "[::1]:10100", "8.8.8.8:443"} {
		if err := dialUDP(tr, addr); isProxyRefusal(err) {
			t.Errorf("%s: expected to be allowed, got %v", addr, err)
		}
	}
}

func TestProxyTransportConfig(t *testing.T) {
	tr := proxyTransport(t)
	if tr.Proxy != nil || tr.DialTLS != nil || tr.DialTLSContext != nil || tr.DialContext == nil {
		t.Error("proxy transport must use only the guarded DialContext")
	}
}

func TestProxyHandlerRefusesInternalURLs(t *testing.T) {
	// A proxy that still used http.DefaultTransport would hit this stub instead of the network.
	orig := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = orig })
	http.DefaultTransport = &http.Transport{
		DialContext: func(_ context.Context, _, addr string) (net.Conn, error) {
			return nil, fmt.Errorf("unguarded dial to %s", addr)
		},
	}

	p := newProxy(nil, 1<<20, 1<<20)
	for _, u := range []string{"http://169.254.169.254/latest/meta-data/", "http://[::ffff:10.0.0.1]/"} {
		body, _ := json.Marshal(ProxyRequest{Method: "GET", URL: u})
		rec := httptest.NewRecorder()
		p.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/_p/", strings.NewReader(string(body))))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: expected 200, got %d", u, rec.Code)
		}
		var res ProxyResult
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatal(err)
		}
		if res.Result != nil || !strings.Contains(res.Error, "proxy request refused") {
			t.Errorf("%s: expected proxy refusal, got %+v", u, res)
		}
	}
}
