package leaderboardscoring

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/google/uuid"
)

type RecentScore struct {
	EventType string    `json:"event_type"`
	Score     int64     `json:"score"`
	Timestamp time.Time `json:"timestamp"`
}

type RecentClient struct {
	base   *url.URL
	client *http.Client
}

func NewRecentClient(baseURL string, timeout time.Duration) (*RecentClient, error) {
	base, err := url.Parse(baseURL)
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") || base.Host == "" || timeout <= 0 {
		return nil, fmt.Errorf("scoring: expected an absolute HTTP(S) URL and positive timeout")
	}
	return &RecentClient{base: base, client: &http.Client{Timeout: timeout}}, nil
}

func (c *RecentClient) RecentScores(ctx context.Context, id uuid.UUID, repoID string) ([]RecentScore, error) {
	endpoint := c.base.JoinPath("v1", "projects", id.String(), "recent-scores")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("scoring: create request: %w", err)
	}
	res, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("scoring: get recent scores: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("scoring: unexpected HTTP status %d", res.StatusCode)
	}
	var body struct {
		RepositoryID string        `json:"repository_id"`
		Events       []RecentScore `json:"events"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&body); err != nil {
		return nil, fmt.Errorf("scoring: decode recent scores: %w", err)
	}
	if body.RepositoryID != repoID {
		return nil, fmt.Errorf("scoring: unexpected repository ID")
	}
	return body.Events, nil
}
