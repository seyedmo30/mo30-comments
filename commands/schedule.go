package commands

import (
	"context"
	"time"

	"app/actions"
	"app/services"
	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	settings := services.From(ctx)
	if settings.AutoPublish {
		s.Call("comments:publish-pending", func(ctx context.Context) error {
			_, err := actions.PublishPendingComments(ctx, time.Duration(settings.AutoPublishHours)*time.Hour)
			return err
		}).EveryMinute().WithoutOverlapping()
	}
}
