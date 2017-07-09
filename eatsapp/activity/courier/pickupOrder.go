package courier

import (
	"context"

	"go.uber.org/cadence"
	"go.uber.org/zap"
)

func init() {
	cadence.RegisterActivity(PickUpOrderActivity)
}

// PickUpOrderActivity implements the pick-up order activity.
func PickUpOrderActivity(ctx context.Context, execution cadence.WorkflowExecution, orderID string) (string, error) {
	logger := cadence.GetActivityLogger(ctx)

	err := notifyRestaurant(execution, orderID)
	if err != nil {
		logger.Info("Failed to notify restaurant.", zap.Error(err))
		return "", err
	}

	// save current activity info so it can be completed asynchronously when expense is approved/rejected
	activityInfo := cadence.GetActivityInfo(ctx)

	// register token with external service
	err = pickup(orderID, string(activityInfo.TaskToken))
	if err != nil {
		logger.Info("Failed to dispatch corier order.", zap.Error(err))
		return "", err
	}

	// ErrActivityResultPending is returned from activity's execution to indicate the activity is not completed when it returns.
	// activity will be completed asynchronously when Client.CompleteActivity() is called.
	logger.Info("Successfully dispatched courier.", zap.String("Order ID", orderID))
	return "", cadence.ErrActivityResultPending
}

func notifyRestaurant(execution cadence.WorkflowExecution, orderID string) error {
	url := "http://localhost:8090/restaurant?action=p_sig&id=" + orderID +
		"&workflow_id=" + execution.ID + "&run_id=" + execution.RunID
	return sendPatch(url)
}

func pickup(orderID string, taskToken string) error {
	url := "http://localhost:8090/courier?action=p_token&id=" + orderID + "&task_token=" + taskToken
	return sendPatch(url)
}
