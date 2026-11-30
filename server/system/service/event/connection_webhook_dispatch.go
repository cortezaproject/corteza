package event

import (
	"context"

	"go.uber.org/zap"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/eventbus"
)

// DispatchConnectionWebhook hands a connector event to every TAQ listening to
// it, whether or not another one fails, and logs each failure under msg with
// the TAQ that failed
func DispatchConnectionWebhook(ctx context.Context, log *zap.Logger, msg string, ev *connectionWebhookEvent) {
	err := eventbus.Service().WaitForEach(ctx, ev)
	if err == nil {
		return
	}

	errs := []error{err}
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		errs = joined.Unwrap()
	}

	for _, err := range errs {
		fields := []zap.Field{
			zap.Uint64("ccID", ev.configuredConnectionID),
			zap.String("event", ev.eventType),
			zap.Error(err),
		}
		if taq, ok := automationTypes.FailedTAQOf(err); ok {
			fields = append(fields, zap.Uint64("taqID", taq.ID), zap.String("taq", taq.Name))
		}
		log.Warn(msg, fields...)
	}
}
