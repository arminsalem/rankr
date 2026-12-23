package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gocasters/rankr/pkg/httpserver"
)

func clearWebTestEnvironment(t *testing.T) {
	t.Helper()
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if !strings.HasPrefix(key, "WEB__") {
			continue
		}
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
}

func TestServeWebFlags(t *testing.T) {
	clearWebTestEnvironment(t)

	// A bad port identifies server creation without opening a socket. A bad
	// API URL identifies leaderboard client creation before server creation.
	const config = `
http_server:
  port: 0
leaderboard_api:
  base_url: not-a-url
  timeout: 1s
`
	const invalidPort = "web: create server: invalid port: 0"
	const invalidURL = "web: create leaderboard client:"
	tests := []struct {
		name string
		web  string
		env  map[string]string
		args []string
		want string
	}{
		{name: "both off by default"},
		{name: "project alone", web: "  project: true\n"},
		{name: "leaderboard alone", web: "  leaderboard: true\n"},
		{name: "web only", web: "  enabled: true\n", want: invalidPort},
		{
			name: "web and leaderboard", web: "  enabled: true\n  leaderboard: true\n",
			want: invalidURL,
		},
		{
			name: "environment enables web and leaderboard",
			web:  "  enabled: false\n  leaderboard: false\n",
			env:  map[string]string{"WEB__WEB__ENABLED": "true", "WEB__WEB__LEADERBOARD": "true"},
			want: invalidURL,
		},
		{
			name: "environment disables leaderboard",
			web:  "  enabled: true\n  leaderboard: true\n",
			env:  map[string]string{"WEB__WEB__LEADERBOARD": "false"},
			want: invalidPort,
		},
		{
			name: "explicit web off overrides preview and leaderboard switches",
			web:  "  enabled: true\n  leaderboard: true\n",
			env:  map[string]string{"WEB__WEB__ENABLED": "false"},
			args: []string{"--preview", "--leaderboard"},
		},
		{
			name: "explicit leaderboard switch overrides YAML",
			web:  "  enabled: true\n  leaderboard: true\n",
			args: []string{"--leaderboard=false"},
			want: invalidPort,
		},
		{name: "legacy preview", args: []string{"--preview"}, want: invalidPort},
		{name: "legacy leaderboard", args: []string{"--leaderboard"}, want: invalidURL},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := config
			if tt.web != "" {
				input += "web:\n" + tt.web
			}
			configPath := filepath.Join(t.TempDir(), "config.yml")
			if err := os.WriteFile(configPath, []byte(input), 0600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("CONFIG_PATH", configPath)
			for key, value := range tt.env {
				t.Setenv(key, value)
			}

			root := newRootCommand(serve)
			root.SetArgs(append([]string{"serve"}, tt.args...))
			root.SilenceUsage = true
			root.SilenceErrors = true

			err := root.ExecuteContext(t.Context())
			if tt.want == "" {
				if err != nil {
					t.Fatalf("disabled web should exit successfully, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected error containing %q, got %v", tt.want, err)
			}
		})
	}
}

func TestProjectPage(t *testing.T) {
	clearWebTestEnvironment(t)
	const id = "9a0a1c5c-38c2-4717-b250-54515830b35f"
	for _, tt := range []struct {
		name, id                            string
		projectStatus, scoresStatus, status int
		body, want                          string
	}{
		{"disabled", id, 0, 0, 404, "", ""},
		{"invalid", "bad", 0, 0, 400, "", ""},
		{"private", id, 404, 0, 404, "", ""},
		{"unavailable", id, 500, 0, 502, "", ""},
		{"scores unavailable", id, 200, 503, 502, "", `role="alert"`},
		{"events unavailable", id, 200, 200, 200, `{"total":0,"rows":[]}`, "دریافت رویدادها انجام نشد."},
		{"events mismatch", id, 200, 200, 200, `{"total":0,"rows":[]}`, "دریافت رویدادها انجام نشد."},
		{"empty", id, 200, 200, 200, `{"total":0,"rows":[]}`, "<dd>0</dd>"},
		{"public", id, 200, 200, 200, `{"total":21,"rows":[{"rank":1,"user_id":101,"score":12}]}`, "<dd>21</dd>"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.URL.Path == "/v1/projects/public/"+id && tt.projectStatus != 0:
					w.WriteHeader(tt.projectStatus)
					_, _ = fmt.Fprint(w, `{"repository_id":"5001","owner":"gocasters","name":"rankr","provider":"GITHUB","status":"ACTIVE"}`)
				case r.URL.Path == "/v1/leaderboard/public/5001" && tt.scoresStatus != 0:
					w.WriteHeader(tt.scoresStatus)
					_, _ = fmt.Fprint(w, tt.body)
				case r.URL.Path == "/v1/projects/"+id+"/recent-scores" && tt.projectStatus == 200:
					switch tt.name {
					case "events unavailable":
						w.WriteHeader(503)
					case "events mismatch":
						_, _ = fmt.Fprint(w, `{"repository_id":"42","events":[]}`)
					case "empty":
						_, _ = fmt.Fprint(w, `{"repository_id":"5001","events":[]}`)
					default:
						_, _ = fmt.Fprint(w, `{"repository_id":"5001","events":[{"event_type":"issue_opened","score":3,"timestamp":"2026-11-24T08:10:00Z"}]}`)
					}
				default:
					t.Errorf("unexpected request %s", r.URL)
					w.WriteHeader(500)
				}
			}))
			defer api.Close()
			path := filepath.Join(t.TempDir(), "config.yml")
			config := fmt.Sprintf(`http_server: {port: 8085}
web: {enabled: true}
project_api: {base_url: "%[1]s", timeout: 1s}
scoring_api: {base_url: "%[1]s", timeout: 1s}
leaderboard_api: {base_url: "%[1]s", timeout: 1s}
`, api.URL)
			if err := os.WriteFile(path, []byte(config), 0600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("CONFIG_PATH", path)
			if tt.name != "disabled" {
				t.Setenv("WEB__WEB__PROJECT", "true")
			}
			rec := httptest.NewRecorder()
			root := newRootCommand(func(_ context.Context, server *httpserver.Server) error {
				req := httptest.NewRequest(http.MethodGet, "/projects/"+tt.id, nil)
				if tt.name == "disabled" {
					req.Header.Set("X-User-Info", base64.StdEncoding.EncodeToString([]byte(`{"id":42}`)))
				}
				server.GetRouter().ServeHTTP(rec, req)
				return nil
			})
			root.SetArgs([]string{"serve"})
			if err := root.ExecuteContext(t.Context()); err != nil {
				t.Fatal(err)
			}
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.want) {
				t.Fatalf("got %d %s", rec.Code, rec.Body)
			}
			if tt.name == "empty" && !strings.Contains(rec.Body.String(), "هنوز رویداد امتیازداری ثبت نشده است.") {
				t.Error("missing empty events message")
			}
			if tt.name == "public" {
				for _, want := range []string{"<bdi>rankr</bdi>", "<bdi>gocasters</bdi>", "<bdi>GITHUB</bdi>", "<bdi>ACTIVE</bdi>", "<td>101</td>",
					"issue_opened", "۳ امتیاز", "2026-11-24 08:10"} {
					if !strings.Contains(rec.Body.String(), want) {
						t.Errorf("missing %s", want)
					}
				}
			}
		})
	}
}

func TestServeLeaderboardRoute(t *testing.T) {
	clearWebTestEnvironment(t)

	for _, tt := range []struct {
		enabled    bool
		wantStatus int
	}{
		{enabled: false, wantStatus: http.StatusNotFound},
		{enabled: true, wantStatus: http.StatusOK},
	} {
		t.Run(fmt.Sprintf("enabled=%t", tt.enabled), func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if !tt.enabled {
					t.Error("disabled leaderboard reached the upstream API")
				}
				_, _ = fmt.Fprint(w, `{"project_id":"5001","rows":[{"rank":1,"user_id":101,"score":12}]}`)
			}))
			defer upstream.Close()

			config := fmt.Sprintf(`
http_server:
  port: 8085
web:
  enabled: true
  leaderboard: %t
leaderboard_api:
  base_url: %s
  timeout: 1s
`, tt.enabled, upstream.URL)
			configPath := filepath.Join(t.TempDir(), "config.yml")
			if err := os.WriteFile(configPath, []byte(config), 0600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("CONFIG_PATH", configPath)

			response := httptest.NewRecorder()
			root := newRootCommand(func(_ context.Context, server *httpserver.Server) error {
				request := httptest.NewRequest(http.MethodGet, "/leaderboard?project_id=5001", nil)
				if !tt.enabled {
					// Pass the auth middleware so the test observes the missing route.
					request.Header.Set("X-User-Info", base64.StdEncoding.EncodeToString([]byte(`{"id":42}`)))
				}
				server.GetRouter().ServeHTTP(response, request)
				return nil
			})
			root.SetArgs([]string{"serve"})
			if err := root.ExecuteContext(t.Context()); err != nil {
				t.Fatal(err)
			}
			if response.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d with body %s", tt.wantStatus, response.Code, response.Body)
			}
			if tt.enabled && !strings.Contains(response.Body.String(), "<td>101</td>") {
				t.Errorf("expected leaderboard row in response %s", response.Body)
			}
		})
	}
}
