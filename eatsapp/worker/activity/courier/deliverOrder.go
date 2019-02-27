package courier

import (
	"context"

	"go.uber.org/zap"

	"go.uber.org/cadence/activity"
)

func init() {
	activity.Register(DeliverOrderActivity)
}

// DeliverOrderActivity implements the devliver order activity.
func DeliverOrderActivity(ctx context.Context, orderID string) (string, error) {
	logger := activity.GetLogger(ctx)
	activityInfo := activity.GetInfo(ctx)

	err := deliver(orderID, string(activityInfo.TaskToken))
	if err != nil {
		logger.Info("Failed to dispatch courier order.", zap.Error(err))
		return "", err
	}

	logger.Info("Successfully dispatched courier", zap.String("Order ID", orderID))
	return "", activity.ErrResultPending
}

func deliver(orderID string, taskToken string) error {
	url := "http://localhost:8090/courier?action=c_token&id=" + orderID + "&task_token=" + taskToken
	return sendPatch(url)
}
