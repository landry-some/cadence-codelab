package courier

import (
	"context"

	"go.uber.org/cadence"
	"go.uber.org/zap"
)

func init() {
	cadence.RegisterActivity(DeliverOrderActivity)
}

// DeliverOrderActivity implements the devliver order activity.
func DeliverOrderActivity(ctx context.Context, orderID string) (string, error) {
	logger := cadence.GetActivityLogger(ctx)

	// save current activity info so it can be completed asynchronously when expense is approved/rejected
	activityInfo := cadence.GetActivityInfo(ctx)

	// register token with external service
	err := deliver(orderID, string(activityInfo.TaskToken))
	if err != nil {
		logger.Info("Failed to dispatch corier order.", zap.Error(err))
		return "", err
	}

	// ErrActivityResultPending is returned from activity's execution to indicate the activity is not completed when it returns.
	// activity will be completed asynchronously when Client.CompleteActivity() is called.
	logger.Info("Successfully dispatched courier.", zap.String("Order ID", orderID))
	return "", cadence.ErrActivityResultPending
}

func deliver(orderID string, taskToken string) error {
	url := "http://localhost:8090/courier?action=c_token&id=" + orderID + "&task_token=" + taskToken
	return sendPatch(url)
}
