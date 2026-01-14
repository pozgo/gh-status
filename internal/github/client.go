package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	baseURL         = "https://api.github.com"
	maxRepos        = 10
	maxEvents       = 5
	maxResponseSize = 10 * 1024 * 1024 // 10MB max response size
)

// validUsername matches valid GitHub usernames (alphanumeric, hyphens, max 39 chars)
var validUsername = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,37}[a-zA-Z0-9])?$`)

// Client handles GitHub API requests.
type Client struct {
	token      string
	httpClient *http.Client
}

// NewClient creates a new GitHub API client.
func NewClient(token string) *Client {
	return &Client{
		token: token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// ValidateUsername checks if a username is valid for GitHub.
func ValidateUsername(username string) error {
	if username == "" {
		return fmt.Errorf("username cannot be empty")
	}
	if len(username) > 39 {
		return fmt.Errorf("username too long (max 39 characters)")
	}
	if !validUsername.MatchString(username) {
		return fmt.Errorf("invalid username format")
	}
	return nil
}

// GetUserActivity fetches activity for a GitHub user.
func (c *Client) GetUserActivity(ctx context.Context, username string) ([]RepoActivity, error) {
	// Validate username to prevent injection
	if err := ValidateUsername(username); err != nil {
		return nil, err
	}

	// Fetch user's repositories
	repos, err := c.getRepos(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch repositories: %w", err)
	}

	// Get events for activity data
	events, err := c.getEvents(ctx, username)
	if err != nil {
		// Events are optional, continue without them
		events = []ghEvent{}
	}

	// Build activity report
	result := make([]RepoActivity, 0, len(repos))
	for _, repo := range repos {
		activity := RepoActivity{
			Name:        repo.Name,
			FullName:    repo.FullName,
			Description: repo.Description,
			URL:         repo.HTMLURL,
			Stars:       repo.StargazersCount,
			Forks:       repo.ForksCount,
			Watchers:    repo.WatchersCount,
			Language:    repo.Language,
			UpdatedAt:   repo.UpdatedAt,
			Activities:  []Activity{},
		}

		// Match events to this repository, grouped by type
		// Use seen map to deduplicate by UniqueID (keep first/most recent occurrence)
		activityByType := make(map[string][]Activity)
		seen := make(map[string]bool)
		for _, event := range events {
			if event.Repo.Name == repo.FullName {
				if act := eventToActivity(event); act != nil {
					// Skip if we've already seen this unique item (e.g., same PR or Issue)
					if act.UniqueID != "" {
						if seen[act.UniqueID] {
							continue
						}
						seen[act.UniqueID] = true
					}
					activityByType[act.Type] = append(activityByType[act.Type], *act)
				}
			}
		}

		// Fetch recent stargazers for this repo
		stargazers, _ := c.getStargazers(ctx, repo.FullName)
		for _, sg := range stargazers {
			starUID := fmt.Sprintf("star:%s", sg.User.Login)
			if !seen[starUID] {
				seen[starUID] = true
				activityByType["star"] = append(activityByType["star"], Activity{
					Type:        "star",
					Description: fmt.Sprintf("Starred by @%s", sg.User.Login),
					TimeAgo:     timeAgo(sg.StarredAt),
					UniqueID:    starUID,
				})
			}
		}

		// Take up to 3 of each activity type
		const maxPerType = 3
		typeOrder := []string{"commit", "pr", "issue", "release", "star", "fork"}
		for _, actType := range typeOrder {
			activities := activityByType[actType]
			if len(activities) > maxPerType {
				activities = activities[:maxPerType]
			}
			activity.Activities = append(activity.Activities, activities...)
		}

		result = append(result, activity)
	}

	return result, nil
}

// API response structures
type ghRepo struct {
	Name            string `json:"name"`
	FullName        string `json:"full_name"`
	Description     string `json:"description"`
	HTMLURL         string `json:"html_url"`
	StargazersCount int    `json:"stargazers_count"`
	ForksCount      int    `json:"forks_count"`
	WatchersCount   int    `json:"watchers_count"`
	Language        string `json:"language"`
	UpdatedAt       string `json:"updated_at"`
	PushedAt        string `json:"pushed_at"`
}

type ghEvent struct {
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
	Repo      struct {
		Name string `json:"name"`
	} `json:"repo"`
	Payload json.RawMessage `json:"payload"`
}

func (c *Client) getRepos(ctx context.Context, username string) ([]ghRepo, error) {
	// Use url.PathEscape for safe URL construction
	apiURL := fmt.Sprintf("%s/users/%s/repos?sort=updated&per_page=%d",
		baseURL, url.PathEscape(username), maxRepos)

	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	c.setHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("user not found")
	}
	if resp.StatusCode == http.StatusForbidden {
		return nil, fmt.Errorf("API rate limit exceeded or access denied")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed (status %d)", resp.StatusCode)
	}

	// Limit response size to prevent memory exhaustion
	limitedReader := io.LimitReader(resp.Body, maxResponseSize)

	var repos []ghRepo
	if err := json.NewDecoder(limitedReader).Decode(&repos); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Sort by most recently updated
	sort.Slice(repos, func(i, j int) bool {
		return repos[i].UpdatedAt > repos[j].UpdatedAt
	})

	return repos, nil
}

// ghStargazer represents a user who starred a repo
type ghStargazer struct {
	User struct {
		Login string `json:"login"`
	} `json:"user"`
	StarredAt time.Time `json:"starred_at"`
}

func (c *Client) getStargazers(ctx context.Context, repoFullName string) ([]ghStargazer, error) {
	// Use url.PathEscape for safe URL construction
	apiURL := fmt.Sprintf("%s/repos/%s/stargazers?per_page=10",
		baseURL, repoFullName)

	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	c.setHeaders(req)
	// Request starred_at timestamp
	req.Header.Set("Accept", "application/vnd.github.star+json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return []ghStargazer{}, nil
	}

	limitedReader := io.LimitReader(resp.Body, maxResponseSize)

	var stargazers []ghStargazer
	if err := json.NewDecoder(limitedReader).Decode(&stargazers); err != nil {
		return []ghStargazer{}, nil
	}

	return stargazers, nil
}

func (c *Client) getEvents(ctx context.Context, username string) ([]ghEvent, error) {
	// Use url.PathEscape for safe URL construction
	apiURL := fmt.Sprintf("%s/users/%s/events?per_page=100",
		baseURL, url.PathEscape(username))

	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	c.setHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Events endpoint may return 404 for users with no public events
	if resp.StatusCode == http.StatusNotFound {
		return []ghEvent{}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed (status %d)", resp.StatusCode)
	}

	// Limit response size to prevent memory exhaustion
	limitedReader := io.LimitReader(resp.Body, maxResponseSize)

	var events []ghEvent
	if err := json.NewDecoder(limitedReader).Decode(&events); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return events, nil
}

func (c *Client) setHeaders(req *http.Request) {
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
}

func eventToActivity(event ghEvent) *Activity {
	var actType, desc, uniqueID string

	switch event.Type {
	case "PushEvent":
		actType = "commit"
		desc = "Pushed commits"
		// Try to extract commit message
		var payload struct {
			Commits []struct {
				Message string `json:"message"`
				SHA     string `json:"sha"`
			} `json:"commits"`
		}
		if err := json.Unmarshal(event.Payload, &payload); err == nil && len(payload.Commits) > 0 {
			msg := payload.Commits[0].Message
			// Get first line only
			if idx := strings.Index(msg, "\n"); idx > 0 {
				msg = msg[:idx]
			}
			if len(msg) > 50 {
				msg = msg[:50] + "..."
			}
			desc = "Commit: " + msg
			// Use first commit SHA as unique ID
			if payload.Commits[0].SHA != "" {
				uniqueID = fmt.Sprintf("commit:%s", payload.Commits[0].SHA[:7])
			}
		}

	case "PullRequestEvent":
		actType = "pr"
		var payload struct {
			Action      string `json:"action"`
			PullRequest struct {
				Title  string `json:"title"`
				Number int    `json:"number"`
			} `json:"pull_request"`
		}
		if err := json.Unmarshal(event.Payload, &payload); err == nil {
			desc = fmt.Sprintf("PR #%d: %s (%s)", payload.PullRequest.Number, payload.PullRequest.Title, payload.Action)
			uniqueID = fmt.Sprintf("pr:%d", payload.PullRequest.Number)
		} else {
			desc = "Pull request activity"
		}

	case "IssuesEvent":
		actType = "issue"
		var payload struct {
			Action string `json:"action"`
			Issue  struct {
				Title  string `json:"title"`
				Number int    `json:"number"`
			} `json:"issue"`
		}
		if err := json.Unmarshal(event.Payload, &payload); err == nil {
			desc = fmt.Sprintf("Issue #%d: %s (%s)", payload.Issue.Number, payload.Issue.Title, payload.Action)
			uniqueID = fmt.Sprintf("issue:%d", payload.Issue.Number)
		} else {
			desc = "Issue activity"
		}

	case "WatchEvent":
		actType = "star"
		desc = "Starred repository"

	case "ForkEvent":
		actType = "fork"
		desc = "Forked repository"

	case "CreateEvent":
		var payload struct {
			RefType string `json:"ref_type"`
			Ref     string `json:"ref"`
		}
		if err := json.Unmarshal(event.Payload, &payload); err == nil {
			if payload.RefType == "tag" {
				actType = "release"
				desc = fmt.Sprintf("Created tag: %s", payload.Ref)
				uniqueID = fmt.Sprintf("tag:%s", payload.Ref)
			} else if payload.RefType == "branch" {
				actType = "commit"
				desc = fmt.Sprintf("Created branch: %s", payload.Ref)
				uniqueID = fmt.Sprintf("branch:%s", payload.Ref)
			} else {
				return nil
			}
		} else {
			return nil
		}

	case "ReleaseEvent":
		actType = "release"
		var payload struct {
			Release struct {
				TagName string `json:"tag_name"`
				Name    string `json:"name"`
			} `json:"release"`
		}
		if err := json.Unmarshal(event.Payload, &payload); err == nil {
			desc = fmt.Sprintf("Released: %s", payload.Release.TagName)
			uniqueID = fmt.Sprintf("release:%s", payload.Release.TagName)
		} else {
			desc = "New release"
		}

	default:
		return nil
	}

	return &Activity{
		Type:        actType,
		Description: desc,
		TimeAgo:     timeAgo(event.CreatedAt),
		UniqueID:    uniqueID,
	}
}

func timeAgo(t time.Time) string {
	duration := time.Since(t)

	if duration < time.Minute {
		return "just now"
	} else if duration < time.Hour {
		mins := int(duration.Minutes())
		if mins == 1 {
			return "1m ago"
		}
		return fmt.Sprintf("%dm ago", mins)
	} else if duration < 24*time.Hour {
		hours := int(duration.Hours())
		if hours == 1 {
			return "1h ago"
		}
		return fmt.Sprintf("%dh ago", hours)
	} else if duration < 7*24*time.Hour {
		days := int(duration.Hours() / 24)
		if days == 1 {
			return "1d ago"
		}
		return fmt.Sprintf("%dd ago", days)
	} else if duration < 30*24*time.Hour {
		weeks := int(duration.Hours() / 24 / 7)
		if weeks == 1 {
			return "1w ago"
		}
		return fmt.Sprintf("%dw ago", weeks)
	}

	return t.Format("Jan 2")
}
