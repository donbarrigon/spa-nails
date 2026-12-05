package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/models"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Call("prune-tokens", models.PruneTokens).Hourly()
}
