package main

import (
	"errors"
	"net"
	"net/url"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/net/idna"
)

type Signal struct {
	Code   string `json:"code"`
	Weight int    `json:"weight"`
}
type Result struct {
	Level   string   `json:"level"`
	Score   int      `json:"score"`
	Signals []Signal `json:"signals"`
	Version string   `json:"version"`
}

// Analyze examines text only. It has no DNS, HTTP, file or logging operations.
// Weights are educational design choices, not calibrated probabilities.
func Analyze(raw string) (Result, error) {
	r := Result{Signals: []Signal{}, Version: "1.0"}
	invalid := errors.New("invalid_url")
	if len(raw) == 0 || len(raw) > 2048 {
		return r, invalid
	}
	for _, c := range raw {
		if unicode.IsSpace(c) || unicode.IsControl(c) || c == '\\' {
			return r, invalid
		}
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Opaque != "" {
		return r, invalid
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if host == "" {
		return r, invalid
	}
	ip := net.ParseIP(host)
	ascii := host
	if ip == nil {
		ascii, err = idna.Lookup.ToASCII(host)
		if err != nil {
			return r, invalid
		}
		if len(ascii) > 253 {
			return r, invalid
		}
		for _, part := range strings.Split(ascii, ".") {
			if len(part) == 0 || len(part) > 63 || part[0] == '-' || part[len(part)-1] == '-' {
				return r, invalid
			}
			for _, c := range part {
				if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
					return r, invalid
				}
			}
		}
	}
	port := u.Port()
	if strings.HasSuffix(u.Host, ":") {
		return r, invalid
	}
	if port != "" {
		p, e := strconv.Atoi(port)
		if e != nil || p < 1 || p > 65535 {
			return r, invalid
		}
	}
	add := func(code string, weight int) { r.Signals = append(r.Signals, Signal{code, weight}); r.Score += weight }
	if u.Scheme == "http" {
		add("http", 15)
	}
	if u.User != nil {
		add("userinfo", 35)
	}
	if ip != nil {
		add("ip", 20)
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") || !strings.Contains(host, ".") || (ip != nil && (ip.IsPrivate() || ip.IsLoopback() || ip.IsUnspecified() || ip.IsLinkLocalUnicast())) {
		add("local", 20)
	}
	if strings.Contains(ascii, "xn--") {
		add("idn", 10)
	}
	shorteners := map[string]bool{"bit.ly": true, "tinyurl.com": true, "t.co": true, "goo.gl": true, "is.gd": true, "ow.ly": true, "buff.ly": true, "cutt.ly": true, "rb.gy": true}
	if shorteners[ascii] {
		add("shortener", 20)
	}
	if ip == nil && len(strings.Split(ascii, ".")) >= 5 {
		add("subdomains", 10)
	}
	// Punycode's mandatory xn-- prefix is encoding, not suspicious punctuation.
	if strings.Count(strings.ReplaceAll(ascii, "xn--", ""), "-") >= 3 {
		add("hyphens", 10)
	}
	if len(raw) > 300 {
		add("length", 10)
	}
	if port != "" && !((u.Scheme == "https" && port == "443") || (u.Scheme == "http" && port == "80")) {
		add("port", 10)
	}
	decoded, _ := url.PathUnescape(u.EscapedPath())
	content := strings.ToLower(ascii + " " + decoded)
	for _, word := range []string{"verify", "login", "password", "wallet", "prize", "bonus", "urgent", "account-update"} {
		if strings.Contains(content, word) {
			add("pressure", 10)
			break
		}
	}
	query, e := url.ParseQuery(u.RawQuery)
	if e != nil {
		return r, invalid
	}
	for k, v := range query {
		k = strings.ToLower(k)
		if k == "url" || k == "redirect" || k == "redirect_uri" || k == "next" || k == "continue" {
			if len(v) > 0 && (strings.HasPrefix(strings.ToLower(v[0]), "http:") || strings.HasPrefix(strings.ToLower(v[0]), "https:") || strings.HasPrefix(v[0], "//")) {
				add("redirect", 15)
				break
			}
		}
	}
	if r.Score > 100 {
		r.Score = 100
	}
	r.Level = "few"
	if r.Score >= 20 {
		r.Level = "caution"
	}
	if r.Score >= 50 {
		r.Level = "high"
	}
	return r, nil
}
