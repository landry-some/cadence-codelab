package courier

import (
	"context"

	"go.uber.org/zap"

	"go.uber.org/cadence/activity"
	"go.uber.org/cadence/workflow"
)

func init() {
	activity.Register(PickUpOrderActivity)
}

// PickUpOrderActivity implements the pick-up order activity.
func PickUpOrderActivity(ctx context.Context, execution workflow.Execution, orderID string) (string, error) {
	logger := activity.GetLogger(ctx)

	err := notifyRestaurant(execution, orderID)
	if err != nil {
		logger.Info("Failed to notify restaurant.", zap.Error(err))
		return "", err
	}

	activityInfo := activity.GetInfo(ctx)

	err = pickup(orderID, string(activityInfo.TaskToken))
	if err != nil {
		logger.Info("Failed to dispatch courier order.", zap.Error(err))
		return "", err
	}

	logger.Info("Successfully dispatched courier.", zap.String("Order ID", orderID))
	return "", activity.ErrResultPending
}

func notifyRestaurant(execution workflow.Execution, orderID string) error {
	url := "http://localhost:8090/restaurant?action=p_sig&id=" + orderID +
		"&workflow_id=" + execution.ID + "&run_id=" + execution.RunID
	return sendPatch(url)
}

func pickup(orderID string, taskToken string) error {
	url := "http://localhost:8090/courier?action=p_token&id=" + orderID + "&task_token=" + taskToken
	return sendPatch(url)
}
