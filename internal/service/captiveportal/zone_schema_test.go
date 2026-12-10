package captiveportal

import "testing"

func TestValidCorsOrigin(t *testing.T) {
	tests := map[string]bool{
		"https://login.example.com":       true,
		"http://192.0.2.1:8000":           true,
		"https://[2001:db8::1]:8443":      true,
		"http://portal":                   true,
		"https://login.example.com:8443":  true,
		"https://Login.example.com":       false,
		"HTTPS://login.example.com":       false,
		"https://login.example.com/":      false,
		"https://login.example.com/path":  false,
		"https://login.example.com:443":   false,
		"http://login.example.com:80":     false,
		"https://login.example.com:0443":  false,
		"https://login.example.com:0":     false,
		"https://login.example.com:4430":  true,
		"https://login.example.com:70000": false,
		"ftp://login.example.com":         false,
		"login.example.com":               false,
		"https://user@login.example.com":  false,
		"https://login.example.com?x=1":   false,
	}
	for origin, want := range tests {
		if got := validCorsOrigin(origin); got != want {
			t.Errorf("validCorsOrigin(%q) = %v, want %v", origin, got, want)
		}
	}
}
