package integration

import (
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

const repositoryURL = "https://github.com/Sampath942/github-features"

func TestNetlifyRouting(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION_TESTS") != "1" {
		t.Skip("set RUN_INTEGRATION_TESTS=1 to run local integration tests")
	}

	baseURL := os.Getenv("NETLIFY_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8888"
	}
	baseURL = strings.TrimRight(baseURL, "/")

	// Return redirects as they are instead of following them to GitHub.
	client := &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	tests := []struct {
		name         string
		path         string
		wantStatus   int
		wantLocation string
		wantBody     string
	}{
		{name: "homepage", path: "/", wantStatus: http.StatusFound, wantLocation: repositoryURL},
		{name: "unknown path", path: "/foo", wantStatus: http.StatusFound, wantLocation: repositoryURL},
		{name: "nested unknown path", path: "/foo/bar", wantStatus: http.StatusFound, wantLocation: repositoryURL},

		// These files exist in the repository but must not be published.
		{name: "readme is not served", path: "/README.md", wantStatus: http.StatusFound, wantLocation: repositoryURL},
		{name: "go source is not served", path: "/internal/fetchcounts/fetchcounts.go", wantStatus: http.StatusFound, wantLocation: repositoryURL},
		{name: "supabase config is not served", path: "/supabase/config.toml", wantStatus: http.StatusFound, wantLocation: repositoryURL},

		{name: "robots.txt is served", path: "/robots.txt", wantStatus: http.StatusOK, wantBody: "User-agent: *"},

		// A missing username is rejected before a view is recorded.
		{name: "function is not redirected", path: "/.netlify/functions/fetch-counts", wantStatus: http.StatusBadRequest, wantBody: "Username is required"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response, err := client.Get(baseURL + tt.path)
			if err != nil {
				t.Fatalf("request %s: %v", tt.path, err)
			}
			defer response.Body.Close()

			body, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatalf("read response for %s: %v", tt.path, err)
			}
			if response.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", response.StatusCode, tt.wantStatus)
			}
			if got := response.Header.Get("Location"); got != tt.wantLocation {
				t.Errorf("Location = %q, want %q", got, tt.wantLocation)
			}
			if !strings.Contains(string(body), tt.wantBody) {
				t.Errorf("body = %q, want it to contain %q", body, tt.wantBody)
			}
		})
	}
}
