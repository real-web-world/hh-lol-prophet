package server

import "testing"

func TestIsAllowedOrigin(t *testing.T) {
	allowed := []string{
		"https://lol.buffge.com",
		"https://lol.buffge.com:8080",
		"http://localhost:4396",
		"http://127.0.0.1:3000",
	}
	blocked := []string{
		"https://evil.com",
		"https://lol.buffge.com.evil.com",
		"https://notbuffge.com",
		"",
	}
	for _, o := range allowed {
		if !isAllowedOrigin(o) {
			t.Errorf("应允许 Origin: %s", o)
		}
	}
	for _, o := range blocked {
		if isAllowedOrigin(o) {
			t.Errorf("应拒绝 Origin: %s", o)
		}
	}
}
