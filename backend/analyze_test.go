package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAnalyze(t *testing.T) {
	cases := []struct {
		url, level string
		score      int
		signal     string
	}{
		{"https://example.com", "few", 0, ""},
		{"http://example.com", "few", 15, "http"},
		{"http://bank.test@127.0.0.1/verify", "high", 100, "userinfo"},
		{"https://bit.ly/demo", "caution", 20, "shortener"},
		{"https://bit.ly.attacker.test", "few", 0, ""},
		{"https://example.com/?next=https%3A%2F%2Fexample.net", "few", 15, "redirect"},
		{"https://пример.рф", "few", 10, "idn"},
		{"https://xn--e1afmkfd.xn--p1ai", "few", 10, "idn"},
		{"https://[::1]/", "caution", 40, "local"},
		{"https://example.com:443/", "few", 0, ""},
		{"https://one.two.three.example.com/login", "caution", 20, "subdomains"},
	}
	for _, tc := range cases {
		t.Run(tc.url, func(t *testing.T) {
			r, e := Analyze(tc.url)
			if e != nil || r.Level != tc.level || r.Score != tc.score {
				t.Fatalf("got %+v %v", r, e)
			}
			if tc.signal != "" {
				found := false
				for _, s := range r.Signals {
					found = found || s.Code == tc.signal
				}
				if !found {
					t.Fatal("missing signal")
				}
			}
		})
	}
	for _, u := range []string{"", "example.com", "javascript:alert(1)", "file:///etc/passwd", "https://", "https://example.com:99999", "https://example.com:", "https://a b.com", "https://example.com/%zz", "https://foo\\bar.com", "https://-bad.test", "https://a..com", "https://example.com/?x=%zz", strings.Repeat("x", 2049)} {
		if _, e := Analyze(u); e == nil {
			t.Errorf("accepted invalid URL %q", u)
		}
	}
}

func TestAPI(t *testing.T) {
	r := Router()
	cases := []struct {
		body   string
		status int
	}{
		{`{"url":"https://example.com/?token=PRIVATE_SENTINEL","consent":true}`, 200},
		{`{"url":"https://example.com","consent":false}`, 400},
		{`{"url":"https://example.com","consent":true,"extra":1}`, 400},
		{`{"url":"https://example.com","consent":true} {}`, 400},
		{`{"url":"javascript:alert(1)","consent":true}`, 400},
		{`{"url":"` + strings.Repeat("a", 9000) + `","consent":true}`, 400},
	}
	for _, tc := range cases {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "/api/check", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Fatalf("status %d want %d", w.Code, tc.status)
		}
		if strings.Contains(w.Body.String(), "PRIVATE_SENTINEL") || strings.Contains(w.Body.String(), "example.com") {
			t.Fatal("input leaked")
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("missing no-store")
		}
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("POST", "/api/check", bytes.NewBufferString("{}")))
	if w.Code != 415 {
		t.Fatal("content type not enforced")
	}
}

func TestNeverVisitsSubmittedURL(t *testing.T) {
	visits := 0
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { visits++ }))
	defer destination.Close()
	body, _ := json.Marshal(map[string]any{"url": destination.URL, "consent": true})
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/check", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	Router().ServeHTTP(w, req)
	if w.Code != 200 || visits != 0 {
		t.Fatalf("status=%d visits=%d", w.Code, visits)
	}
}

func FuzzAnalyze(f *testing.F) {
	for _, s := range []string{"https://example.com", "https://[::1]", "http://x@y.test/verify", "https://пример.рф"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		r, e := Analyze(s)
		if e == nil && (r.Score < 0 || r.Score > 100) {
			t.Fatal("score out of range")
		}
	})
}
