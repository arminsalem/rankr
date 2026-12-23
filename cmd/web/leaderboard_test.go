package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gocasters/rankr/adapter/leaderboardstat"
	"github.com/gocasters/rankr/adapter/project"
)

func TestProjectDashboard(t *testing.T) {
	view := leaderboardView{
		ProjectID:  "5001",
		Project:    &project.PublicProject{Name: "rankr", Owner: "gocasters", Provider: "GITHUB", Status: "ACTIVE"},
		ShowEvents: true,
		Rows:       []leaderboardstat.PublicLeaderboardRow{{Rank: 1, UserID: 101, Score: 12}},
	}
	var out bytes.Buffer
	if err := renderLeaderboard(&out, view); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`href="https://github.com/gocasters/rankr"`, `id="scores"`, `id="events"`, "فعال",
		`aria-label="حالت تاریک"`, `<progress max="12" value="12"`,
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
	view.Project.Status = "ARCHIVED"
	view.Project.Name = "<script>x</script>"
	view.Rows[0].Score = 0
	view.ShowEvents = false
	out.Reset()
	if err := renderLeaderboard(&out, view); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>x") || strings.Contains(out.String(), `href="#events"`) || strings.Contains(out.String(), "<progress") ||
		!strings.Contains(out.String(), "بایگانی‌شده") {
		t.Error("archived projects must escape names and omit unavailable event navigation")
	}
}

func TestRenderLeaderboard(t *testing.T) {
	tests := []struct {
		name string
		view leaderboardView
		want []string
	}{
		{
			name: "rows",
			view: leaderboardView{
				ProjectID: "5001",
				Rows: []leaderboardstat.PublicLeaderboardRow{
					{Rank: 1, UserID: 101, Score: 12},
				},
			},
			want: []string{
				`dir="rtl"`,
				"5001",
				"<td>1</td>",
				"<td>101</td>",
				"<td>12</td>",
			},
		},
		{
			name: "empty",
			view: leaderboardView{ProjectID: "5001"},
			want: []string{
				`dir="rtl"`,
				"هنوز امتیازی ثبت نشده است.",
			},
		},
		{
			name: "error",
			view: leaderboardView{ProjectID: "5001", Error: true},
			want: []string{
				`dir="rtl"`,
				"دریافت اطلاعات انجام نشد.",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer

			if err := renderLeaderboard(&output, tt.view); err != nil {
				t.Fatalf("render leaderboard: %v", err)
			}

			for _, want := range tt.want {
				if !strings.Contains(output.String(), want) {
					t.Errorf("expected HTML containing %q, got: %s",
						want, output.String())
				}
			}
		})
	}
}

func TestRenderLeaderboardRefresh(t *testing.T) {
	tests := []struct {
		name     string
		preview  bool
		hasError bool
	}{
		{name: "live page"},
		{name: "error page", hasError: true},
		{name: "preview", preview: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer

			err := renderLeaderboard(&output, leaderboardView{
				ProjectID: "1028435569",
				Preview:   tt.preview,
				Error:     tt.hasError,
			})
			if err != nil {
				t.Fatal(err)
			}

			html := output.String()
			hasRefresh := strings.Contains(html, `hx-get="/leaderboard"`)
			if hasRefresh != !tt.preview {
				t.Fatalf("expected refresh=%v, got %v",
					!tt.preview, hasRefresh)
			}

			if tt.preview {
				return
			}

			for _, want := range []string{
				`id="leaderboard-content"`,
				`hx-target="#leaderboard-content"`,
				`hx-select="#leaderboard-content"`,
				`hx-swap="outerHTML"`,
				`name="project_id"`,
				`value="1028435569"`,
			} {
				if !strings.Contains(html, want) {
					t.Errorf("expected HTML containing %q", want)
				}
			}
		})
	}
}
