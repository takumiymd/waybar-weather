package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCategory(t *testing.T) {
	cases := map[int]string{
		0: "clear", 1: "partly-cloudy", 2: "partly-cloudy", 3: "overcast",
		45: "fog", 48: "fog", 51: "rain", 57: "rain", 61: "rain", 67: "rain",
		80: "rain", 82: "rain", 71: "snow", 77: "snow", 85: "snow", 86: "snow",
		95: "thunderstorm", 96: "thunderstorm", 99: "thunderstorm",
		42: "unknown", -1: "unknown",
	}
	for code, want := range cases {
		if got := category(code); got != want {
			t.Errorf("category(%d) = %q, want %q", code, got, want)
		}
	}
}

func TestJoinNonEmpty(t *testing.T) {
	if got := joinNonEmpty("Vancouver", "", "Canada"); got != "Vancouver, Canada" {
		t.Errorf("joinNonEmpty = %q", got)
	}
	if got := joinNonEmpty("", "", ""); got != "" {
		t.Errorf("joinNonEmpty all-empty = %q", got)
	}
}

func TestHTTPJSONStatusCheck(t *testing.T) {
	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"ok":true}`))
	}))
	defer okSrv.Close()

	var okOut struct {
		OK bool `json:"ok"`
	}
	if err := httpJSON(okSrv.URL, &okOut); err != nil || !okOut.OK {
		t.Fatalf("expected 200 JSON to succeed, got out=%+v err=%v", okOut, err)
	}

	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"error":true,"reason":"rate limit"}`))
	}))
	defer errSrv.Close()

	var errOut map[string]interface{}
	if err := httpJSON(errSrv.URL, &errOut); err == nil {
		t.Fatal("expected non-2xx response to return an error")
	}
}
