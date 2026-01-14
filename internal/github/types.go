// Package github provides GitHub API client and types.
package github

// RepoActivity represents activity data for a repository.
type RepoActivity struct {
	Name        string
	FullName    string
	Description string
	URL         string
	Stars       int
	Forks       int
	Watchers    int
	Language    string
	UpdatedAt   string
	Activities  []Activity
}

// Activity represents a single activity event.
type Activity struct {
	Type        string // commit, pr, issue, star, fork, watch, release
	Description string
	TimeAgo     string
	URL         string
	UniqueID    string // For deduplication (e.g., "pr:11", "issue:9")
}

// UserInfo represents basic GitHub user information.
type UserInfo struct {
	Login     string
	Name      string
	AvatarURL string
	Bio       string
	Followers int
	Following int
	PublicRepos int
}
