package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCompareSemVer(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"v1.2.1", "1.2.0", 1},
		{"1.2.0", "1.2.0", 0},
		{"1.1.9", "1.2.0", -1},
		{"1.2.0", "1.2.0-rc.3", 1},
		{"1.2.0-rc.4", "1.2.0-rc.3", 1},
		{"v2.0.0", "1.9.9", 1},
	}

	for _, tc := range cases {
		if got := compareSemVer(tc.a, tc.b); got != tc.want {
			t.Fatalf("compareSemVer(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestCheckForUpdateFromURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_name":"v1.3.0","html_url":"https://github.com/Dabuguo9jiaru/Q-solver-plus/releases/tag/v1.3.0","body":"新增自动更新提醒"}`))
	}))
	defer srv.Close()

	info := checkForUpdateFromURL(srv.URL, "1.2.0", 2*time.Second)
	if !info.HasUpdate {
		t.Fatalf("expected HasUpdate=true, got %+v", info)
	}
	if info.LatestVersion != "1.3.0" || info.ReleaseURL == "" {
		t.Fatalf("unexpected UpdateInfo: %+v", info)
	}

	same := checkForUpdateFromURL(srv.URL, "1.3.0", 2*time.Second)
	if same.HasUpdate {
		t.Fatalf("expected HasUpdate=false when versions match, got %+v", same)
	}
}

func TestOpenUpdateURLValidation(t *testing.T) {
	a := &App{}
	if err := a.OpenUpdateURL("https://evil.example.com/phish"); err == nil {
		t.Fatalf("expected error for untrusted update URL")
	}
	if err := a.OpenUpdateURL("https://github.com/Dabuguo9jiaru/Q-solver-plus/releases/tag/v1.3.0"); err != nil {
		t.Fatalf("expected official GitHub release URL to pass, got %v", err)
	}
}
