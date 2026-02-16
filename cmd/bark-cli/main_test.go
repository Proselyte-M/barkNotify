package main

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"
)

func TestParseDeviceKeys(t *testing.T) {
	ok := `["k1","k2"]`
	arr, err := parseDeviceKeys(ok)
	if err != nil || len(arr) != 2 || arr[0] != "k1" || arr[1] != "k2" {
		t.Fatalf("expected 2 keys, got %v, err=%v", arr, err)
	}
	bad := `{"a":1}`
	if _, err := parseDeviceKeys(bad); err == nil {
		t.Fatalf("expected error for non-array json")
	}
}

func TestValidateServer(t *testing.T) {
	if !validateServer("http://x") || !validateServer("https://y") {
		t.Fatalf("expected valid prefixes")
	}
	if validateServer("ftp://z") {
		t.Fatalf("expected invalid prefix")
	}
}

func TestBuildURL(t *testing.T) {
	u, err := buildURL("https://example.com")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if u != "https://example.com/push" {
		t.Fatalf("unexpected url: %s", u)
	}
	u2, _ := buildURL("https://example.com/api/")
	if u2 != "https://example.com/api/push" {
		t.Fatalf("unexpected url: %s", u2)
	}
}

func TestGetTimeout(t *testing.T) {
	os.Unsetenv("BARK_TIMEOUT")
	d := getTimeout()
	if d != 10*time.Second {
		t.Fatalf("expected 10s, got %v", d)
	}
	os.Setenv("BARK_TIMEOUT", "2")
	d = getTimeout()
	if d != 2*time.Second {
		t.Fatalf("expected 2s, got %v", d)
	}
	os.Setenv("BARK_TIMEOUT", "-1")
	d = getTimeout()
	if d != 10*time.Second {
		t.Fatalf("negative -> default, got %v", d)
	}
}

func TestAddIfNotEmpty(t *testing.T) {
	p := payload{}
	addIfNotEmpty(p, "s", "x")
	addIfNotEmpty(p, "empty", "")
	addIfNotEmpty(p, "arr", []string{"a"})
	addIfNotEmpty(p, "arrEmpty", []string{})
	addIfNotEmpty(p, "intZero", 0)
	addIfNotEmpty(p, "intNonZero", 1)
	if _, ok := p["s"]; !ok {
		t.Fatal("missing s")
	}
	if _, ok := p["empty"]; ok {
		t.Fatal("should not include empty")
	}
	if _, ok := p["arr"]; !ok {
		t.Fatal("missing arr")
	}
	if _, ok := p["arrEmpty"]; ok {
		t.Fatal("should not include arrEmpty")
	}
	if _, ok := p["intZero"]; ok {
		t.Fatal("should not include intZero")
	}
	if _, ok := p["intNonZero"]; !ok {
		t.Fatal("missing intNonZero")
	}
}

// minimal HTTP proxy that forwards requests to target
func startProxy(t *testing.T) (*httptest.Server, url.URL) {
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Serve CONNECT for https or forward for http
		if r.Method == http.MethodConnect {
			hij, ok := w.(http.Hijacker)
			if !ok {
				t.Fatal("hijacking not supported")
			}
			conn, _, err := hij.Hijack()
			if err != nil {
				t.Fatalf("hijack: %v", err)
			}
			targetConn, err := net.Dial("tcp", r.Host)
			if err != nil {
				t.Fatalf("dial: %v", err)
			}
			_, _ = conn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))
			go func() {
				defer conn.Close()
				defer targetConn.Close()
				go func() { ioCopy(conn, targetConn) }()
				ioCopy(targetConn, conn)
			}()
			return
		}
		// http: forward
		req := r.Clone(r.Context())
		req.URL.Scheme = "http"
		req.URL.Host = req.Host
		resp, err := http.DefaultTransport.RoundTrip(req)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		defer resp.Body.Close()
		for k, vs := range resp.Header {
			for _, v := range vs {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(resp.StatusCode)
		_, _ = ioCopy(w, resp.Body)
	}))
	t.Cleanup(proxy.Close)
	u, _ := url.Parse(proxy.URL)
	return proxy, *u
}

func ioCopy(dst io.Writer, src io.Reader) (int64, error) {
	return io.Copy(dst, src)
}

func TestClientProxy(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte(`ok`))
	}))
	defer s.Close()
	_, pu := startProxy(t)
	os.Setenv("BARK_PROXY", pu.String())
	defer os.Unsetenv("BARK_PROXY")
	c := getClient()
	req, _ := http.NewRequest(http.MethodGet, s.URL, nil)
	resp, err := c.Do(req)
	if err != nil {
		t.Fatalf("client do err: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("unexpected status: %d", resp.StatusCode)
	}
}

func TestPostWithRetry(t *testing.T) {
	os.Unsetenv("BARK_PROXY")
	attempts := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 2 {
			w.WriteHeader(500)
			w.Write([]byte("err"))
			return
		}
		w.WriteHeader(201)
		w.Write([]byte(`ok`))
	}))
	defer s.Close()
	c := getClient()
	resp, body, err := postWithRetry(c, s.URL, []byte(`{}`), false)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resp.StatusCode != 201 {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
	var v string
	if err := json.Unmarshal(body, &v); err == nil {
		// body is not json 'ok', this is fine; just ensure non-nil
	}
}
