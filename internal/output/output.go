// Package output handles formatting and displaying results.
package output

import (
	"fmt"
	"strings"
	"time"

	"github.com/polinux/gh-status/internal/github"
)

// Mode represents the output format mode.
type Mode int

const (
	// ModeBeautiful is the default colorful output with Unicode symbols.
	ModeBeautiful Mode = iota
	// ModePlain is simple text output without colors or special characters.
	ModePlain
	// ModeTelegram is output formatted for Telegram messages.
	ModeTelegram
)

// Renderer handles output rendering in different modes.
type Renderer struct {
	mode Mode
}

// NewRenderer creates a new output renderer.
func NewRenderer(mode Mode) *Renderer {
	return &Renderer{mode: mode}
}

// RenderReport renders a complete activity report.
func (r *Renderer) RenderReport(user string, repos []github.RepoActivity) string {
	switch r.mode {
	case ModePlain:
		return r.renderPlain(user, repos)
	case ModeTelegram:
		return r.renderTelegram(user, repos)
	default:
		return r.renderBeautiful(user, repos)
	}
}

func (r *Renderer) renderBeautiful(user string, repos []github.RepoActivity) string {
	var sb strings.Builder

	timestamp := time.Now().Format("2006-01-02 15:04:05")

	// Header - horizontal lines only to avoid terminal alignment issues
	sb.WriteString("\n")
	sb.WriteString("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	sb.WriteString(fmt.Sprintf("  \033[1;36mGitHub Activity Report:\033[0m \033[1;33m%s\033[0m\n", user))
	sb.WriteString(fmt.Sprintf("  \033[2mGenerated: %s\033[0m\n", timestamp))
	sb.WriteString("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")

	if len(repos) == 0 {
		sb.WriteString("\n  \033[2mNo recent activity found.\033[0m\n\n")
		return sb.String()
	}

	for i, repo := range repos {
		sb.WriteString("\n")
		sb.WriteString(fmt.Sprintf("\033[1;34m📦 Repository: %s\033[0m\n", repo.Name))
		sb.WriteString(fmt.Sprintf("   ⭐ Stars: \033[33m%s\033[0m  🍴 Forks: \033[33m%s\033[0m  👁️  Watchers: \033[33m%s\033[0m\n",
			formatNumber(repo.Stars),
			formatNumber(repo.Forks),
			formatNumber(repo.Watchers)))

		if repo.Description != "" {
			sb.WriteString(fmt.Sprintf("   \033[2m%s\033[0m\n", truncate(repo.Description, 60)))
		}

		if len(repo.Activities) > 0 {
			sb.WriteString("\n   \033[1mRecent Activity:\033[0m\n")
			for j, activity := range repo.Activities {
				prefix := "├─"
				if j == len(repo.Activities)-1 {
					prefix = "└─"
				}
				icon := getActivityIcon(activity.Type)
				sb.WriteString(fmt.Sprintf("   %s %s %s \033[2m(%s)\033[0m\n",
					prefix, icon, activity.Description, activity.TimeAgo))
			}
		}

		if i < len(repos)-1 {
			sb.WriteString("\n   \033[2m─────────────────────────────────────────────────────────\033[0m")
		}
	}

	sb.WriteString("\n")
	return sb.String()
}

func (r *Renderer) renderPlain(user string, repos []github.RepoActivity) string {
	var sb strings.Builder

	timestamp := time.Now().Format("2006-01-02 15:04:05")

	sb.WriteString(fmt.Sprintf("GitHub Activity Report: %s\n", user))
	sb.WriteString(fmt.Sprintf("Generated: %s\n", timestamp))
	sb.WriteString(strings.Repeat("-", 50) + "\n")

	if len(repos) == 0 {
		sb.WriteString("\nNo recent activity found.\n")
		return sb.String()
	}

	for _, repo := range repos {
		sb.WriteString(fmt.Sprintf("\nRepository: %s\n", repo.Name))
		sb.WriteString(fmt.Sprintf("Stars: %d | Forks: %d | Watchers: %d\n",
			repo.Stars, repo.Forks, repo.Watchers))

		if repo.Description != "" {
			sb.WriteString(fmt.Sprintf("Description: %s\n", truncate(repo.Description, 60)))
		}

		if len(repo.Activities) > 0 {
			sb.WriteString("\nRecent Activity:\n")
			for _, activity := range repo.Activities {
				sb.WriteString(fmt.Sprintf("- [%s] %s (%s)\n",
					activity.Type, activity.Description, activity.TimeAgo))
			}
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

func (r *Renderer) renderTelegram(user string, repos []github.RepoActivity) string {
	var sb strings.Builder

	timestamp := time.Now().Format("2006-01-02 15:04")

	// Telegram-safe header (using basic markdown)
	sb.WriteString(fmt.Sprintf("*GitHub Activity: %s*\n", escapeTelegram(user)))
	sb.WriteString(fmt.Sprintf("_%s_\n", timestamp))
	sb.WriteString("\n")

	if len(repos) == 0 {
		sb.WriteString("No recent activity found.\n")
		return sb.String()
	}

	// Limit repos for Telegram message size
	maxRepos := 5
	if len(repos) > maxRepos {
		repos = repos[:maxRepos]
	}

	for _, repo := range repos {
		sb.WriteString(fmt.Sprintf("*%s*\n", escapeTelegram(repo.Name)))
		sb.WriteString(fmt.Sprintf("Stars: %d | Forks: %d\n",
			repo.Stars, repo.Forks))

		// Limit activities for Telegram
		maxActivities := 3
		activities := repo.Activities
		if len(activities) > maxActivities {
			activities = activities[:maxActivities]
		}

		for _, activity := range activities {
			icon := getActivityIconSimple(activity.Type)
			sb.WriteString(fmt.Sprintf("%s %s\n",
				icon, truncate(activity.Description, 40)))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

func getActivityIcon(activityType string) string {
	switch activityType {
	case "commit":
		return "🔨"
	case "pr":
		return "🔀"
	case "issue":
		return "📋"
	case "star":
		return "⭐"
	case "fork":
		return "🍴"
	case "watch":
		return "👁️"
	case "release":
		return "🏷️"
	default:
		return "📌"
	}
}

func getActivityIconSimple(activityType string) string {
	switch activityType {
	case "commit":
		return "[C]"
	case "pr":
		return "[PR]"
	case "issue":
		return "[I]"
	case "star":
		return "[*]"
	case "fork":
		return "[F]"
	default:
		return "[-]"
	}
}

func formatNumber(n int) string {
	if n >= 1000 {
		return fmt.Sprintf("%.1fk", float64(n)/1000)
	}
	return fmt.Sprintf("%d", n)
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func escapeTelegram(s string) string {
	// Escape special Telegram markdown characters
	replacer := strings.NewReplacer(
		"_", "\\_",
		"*", "\\*",
		"[", "\\[",
		"]", "\\]",
		"(", "\\(",
		")", "\\)",
		"~", "\\~",
		"`", "\\`",
		">", "\\>",
		"#", "\\#",
		"+", "\\+",
		"-", "\\-",
		"=", "\\=",
		"|", "\\|",
		"{", "\\{",
		"}", "\\}",
		".", "\\.",
		"!", "\\!",
	)
	return replacer.Replace(s)
}
