package restaurant

import (
	"context"
	"go.uber.org/zap"
	"time"

	"go.uber.org/cadence/activity"
)

func init() {
	activity.Register(EstimateETAActivity)
}

// EstimateETAActivity implements the estimate eta activity.
func EstimateETAActivity(ctx context.Context, orderID string) (time.Duration, error) {
	time.Sleep(time.Second * 5)
	eta := time.Minute * 20

	activity.GetLogger(ctx).Info("Computed restaurant ready ETA", zap.Duration("ETA", eta))
	return eta, nil
}
