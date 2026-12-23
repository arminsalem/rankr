package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/gocasters/rankr/adapter/leaderboardstat"
	"github.com/gocasters/rankr/adapter/project"
)

func TestPublicIdentity(t *testing.T) {
	for _, tt := range []struct {
		name, profile     string
		public, anonymous bool
	}{
		{"published", `{"privacy_mode":"real","github_username":"test-dev","github_id":101}`, true, false},
		{"private", `{"privacy_mode":"anonymous","github_username":"test-dev","github_id":101}`, false, true},
		{"unknown visibility", `{"github_username":"test-dev","github_id":101}`, false, true},
		{"other user", `{"privacy_mode":"real","github_username":"test-dev","github_id":202}`, false, true},
		{"bad handle", `{"privacy_mode":"real","github_username":"test-dev/settings","github_id":101}`, false, true},
		{"legacy", "null", false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var data leaderboardstat.PublicLeaderboard
			if err := json.Unmarshal([]byte(`{"rows":[{"rank":1,"user_id":101,"score":15,"public_profile":`+tt.profile+`}]}`), &data); err != nil {
				t.Fatal(err)
			}
			for _, repo := range []*project.PublicProject{nil, {Name: "rankr", Owner: "gocasters"}} {
				var out bytes.Buffer
				if err := renderLeaderboard(&out, leaderboardView{Project: repo, Rows: data.Rows}); err != nil {
					t.Fatal(err)
				}
				html := out.String()
				for _, match := range []string{`href="https://github.com/test-dev"`, "test-dev", "avatars.githubusercontent.com/u/101", "<img "} {
					if strings.Contains(html, match) != tt.public {
						t.Errorf("unexpected exposure of %q, want public=%v", match, tt.public)
					}
				}
				if strings.Contains(html, "<td>101</td>") != (!tt.anonymous && !tt.public) || strings.Contains(html, "ناشناس") != tt.anonymous {
					t.Error("only legacy rows should show the numeric ID, withheld profiles must stay anonymous")
				}
				if !strings.Contains(html, `aria-label="حالت تاریک"`) {
					t.Error("missing theme switch")
				}
			}
		})
	}
}
