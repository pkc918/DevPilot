package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		left, right string
		want        int
	}{
		{"0.2.0", "0.1.9", 1},
		{"v0.1.9", "0.2.0", -1},
		{"1.0.0", "1", 0},
		{"2.0.0-beta", "1.9.9", 1},
		{"0.2.0", "0.2.0", 0},
	}
	for _, tc := range tests {
		got := CompareVersions(tc.left, tc.right)
		if (got > 0) != (tc.want > 0) || (got < 0) != (tc.want < 0) {
			t.Errorf("CompareVersions(%q, %q) = %d, want sign of %d", tc.left, tc.right, got, tc.want)
		}
	}
}

func TestHTTPUpdateChecker(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Errorf("missing User-Agent")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_name":"v0.2.0","html_url":"https://github.com/pkc918/DevPilot/releases/tag/v0.2.0"}`))
	}))
	defer server.Close()

	checker := &HTTPUpdateChecker{Client: server.Client(), Endpoint: server.URL}
	status, err := checker.Check(context.Background(), "0.1.9")
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !status.HasUpdate || status.LatestVersion != "0.2.0" || status.CurrentVersion != "0.1.9" {
		t.Fatalf("unexpected update status: %+v", status)
	}
	if !strings.HasSuffix(status.ReleaseURL, "/v0.2.0") {
		t.Fatalf("unexpected release URL: %q", status.ReleaseURL)
	}

	status, err = checker.Check(context.Background(), "0.2.0")
	if err != nil {
		t.Fatalf("Check current version: %v", err)
	}
	if status.HasUpdate {
		t.Fatalf("same version reported an update: %+v", status)
	}
}

func TestHTTPUpdateCheckerErrors(t *testing.T) {
	t.Run("http status", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
		}))
		defer server.Close()
		checker := &HTTPUpdateChecker{Client: server.Client(), Endpoint: server.URL}
		if _, err := checker.Check(context.Background(), AppVersion); err == nil || !strings.Contains(err.Error(), "503") {
			t.Fatalf("expected HTTP status error, got %v", err)
		}
	})

	t.Run("missing tag", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"html_url":"https://github.com/pkc918/DevPilot/releases/latest"}`))
		}))
		defer server.Close()
		checker := &HTTPUpdateChecker{Client: server.Client(), Endpoint: server.URL}
		if _, err := checker.Check(context.Background(), AppVersion); err == nil {
			t.Fatal("expected missing version error")
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`not json`))
		}))
		defer server.Close()
		checker := &HTTPUpdateChecker{Client: server.Client(), Endpoint: server.URL}
		if _, err := checker.Check(context.Background(), AppVersion); err == nil {
			t.Fatal("expected JSON parse error")
		}
	})
}

func TestIsDevPilotReleaseURL(t *testing.T) {
	valid := []string{
		"https://github.com/pkc918/DevPilot/releases/latest",
		"https://github.com/pkc918/DevPilot/releases/tag/v0.2.0",
	}
	for _, value := range valid {
		if !IsDevPilotReleaseURL(value) {
			t.Errorf("%q should be allowed", value)
		}
	}
	invalid := []string{
		"",
		"http://github.com/pkc918/DevPilot/releases/latest",
		"https://github.com/other/DevPilot/releases/latest",
		"https://github.com/pkc918/DevPilot.evil/releases/latest",
		"https://github.com/pkc918/DevPilot/issues/1",
		"https://github.com/pkc918/DevPilot/releases/../../other/repo",
		"https://github.com/pkc918/DevPilot/releases%2F..%2F..%2Fother",
		"https://user@github.com/pkc918/DevPilot/releases/latest",
		"https://github.com:8443/pkc918/DevPilot/releases/latest",
		"javascript:alert(1)",
	}
	for _, value := range invalid {
		if IsDevPilotReleaseURL(value) {
			t.Errorf("%q should be rejected", value)
		}
	}
}
