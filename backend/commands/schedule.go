package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/booking"
	"app/models"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Call("prune-tokens", models.PruneTokens).Hourly()
	// Avisa al encargado de quien no llegó pasada la tolerancia.
	s.Call("late-arrivals", booking.NotifyLateArrivals).EveryMinute().WithoutOverlapping()
	s.Call("reminders", booking.SendReminders).EveryMinute().WithoutOverlapping()
	// Avisa al encargado de los ítems que vencieron sin confirmar.
	s.Call("unconfirmed", booking.NotifyUnconfirmed).EveryMinute().WithoutOverlapping()
}
