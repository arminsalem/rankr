package main

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"strconv"
	"strings"

	"github.com/gocasters/rankr/adapter/leaderboardscoring"
	"github.com/gocasters/rankr/adapter/leaderboardstat"
	"github.com/gocasters/rankr/adapter/project"
)

//go:embed templates/*.html
var leaderboardTemplates embed.FS

type leaderboardView struct {
	ProjectID   string
	Rows        []leaderboardstat.PublicLeaderboardRow
	Error       bool
	Preview     bool
	Project     *project.PublicProject
	Total       *uint64
	ShowEvents  bool
	EventsError bool
	Events      []leaderboardscoring.RecentScore
}

func (leaderboardView) EventLabel(kind string) string {
	labels := map[string]string{
		"issue_opened":        "ثبت ایشو",
		"issue_closed":        "بستن ایشو",
		"issue_comment":       "نظر روی ایشو",
		"pull_request_opened": "ایجاد پول‌ریکوئست",
		"pull_request_closed": "بستن پول‌ریکوئست",
		"pull_request_review": "بررسی پول‌ریکوئست",
		"commit_push":         "ارسال کامیت",
	}
	if label, ok := labels[kind]; ok {
		return label
	}
	return kind
}

func (leaderboardView) PersianScore(score int64) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return '۰' + r - '0'
		}
		return r
	}, strconv.FormatInt(score, 10))
}

// Never infer a public profile from the score's numeric ID alone.
func (leaderboardView) PublicLogin(row leaderboardstat.PublicLeaderboardRow) string {
	p := row.Profile
	if p == nil || p.PrivacyMode != "real" || row.UserID == 0 || p.GitHubID != row.UserID {
		return ""
	}
	name := p.Username
	if len(name) == 0 || len(name) > 39 || name[0] == '-' || name[len(name)-1] == '-' || strings.Contains(name, "--") {
		return ""
	}
	for _, c := range name {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-') {
			return ""
		}
	}
	return name
}

// Identicon draws a mirrored 5x5 pattern from the public numeric contributor ID.
func (leaderboardView) Identicon(id uint64) [25]bool {
	bits := (id * 0x9e3779b97f4a7c15) >> 49
	var cells [25]bool
	for i := range 25 {
		x := i % 5
		cells[i] = bits&(1<<(i/5*3+min(x, 4-x))) != 0
	}
	return cells
}

func renderLeaderboard(w io.Writer, view leaderboardView) error {
	page, err := template.ParseFS(
		leaderboardTemplates,
		"templates/leaderboard.html",
		"templates/project.html",
	)

	if err != nil {
		return fmt.Errorf("web: parse leaderboard template: %w", err)
	}

	if err := page.Execute(w, view); err != nil {
		return fmt.Errorf("web: render leaderboard: %w", err)
	}

	return nil
}
