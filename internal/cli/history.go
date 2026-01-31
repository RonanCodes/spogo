package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/steipete/spogo/internal/app"
	"github.com/steipete/spogo/internal/output"
	"github.com/steipete/spogo/internal/spotify"
)

type HistoryCmd struct {
	Limit  int    `help:"Limit results (max 50)." default:"20"`
	Before string `help:"Unix timestamp (ms) - return tracks played before this."`
	After  string `help:"Unix timestamp (ms) - return tracks played after this."`
}

func (c *HistoryCmd) Run(ctx *app.Context) error {
	client, err := ctx.Spotify()
	if err != nil {
		return err
	}

	result, err := client.RecentlyPlayed(context.Background(), c.Limit, c.Before, c.After)
	if err != nil {
		return err
	}

	if len(result.Items) == 0 {
		fmt.Println("No recently played tracks.")
		return nil
	}

	plain, human := renderHistory(ctx.Output, result)
	payload := map[string]any{"total": result.Total, "items": result.Items}
	return ctx.Output.Emit(payload, plain, human)
}

func renderHistory(w *output.Writer, result spotify.RecentlyPlayedResult) (plain []string, human []string) {
	plain = make([]string, 0, len(result.Items))
	human = make([]string, 0, len(result.Items))

	for _, item := range result.Items {
		playedAt := item.PlayedAt
		if t, err := time.Parse(time.RFC3339, item.PlayedAt); err == nil {
			playedAt = t.Local().Format("Jan 02 15:04")
		}

		artists := strings.Join(item.Item.Artists, ", ")
		duration := formatDuration(item.Item.DurationMS)

		// Plain format: played_at \t track_id \t name \t artists \t duration \t uri
		plain = append(plain, fmt.Sprintf("%s\t%s\t%s\t%s\t%s\t%s",
			playedAt, item.Item.ID, item.Item.Name, artists, duration, item.Item.URI))

		// Human format with colors
		human = append(human, fmt.Sprintf("%s  %s by %s (%s)",
			w.Theme.Muted(playedAt),
			w.Theme.Accent(item.Item.Name),
			artists,
			duration))
	}
	return plain, human
}

func formatDuration(ms int) string {
	if ms <= 0 {
		return ""
	}
	d := time.Duration(ms) * time.Millisecond
	m := int(d.Minutes())
	s := int(d.Seconds()) % 60
	return fmt.Sprintf("%d:%02d", m, s)
}
