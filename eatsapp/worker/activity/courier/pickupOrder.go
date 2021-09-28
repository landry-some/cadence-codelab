package courier

import (
	//
	// Commented-out imports should later be uncommented when implementation is complete
	//

	"context"
	"errors"

	"go.uber.org/cadence/activity"
	"go.uber.org/cadence/workflow"
	// "go.uber.org/zap"
)

func init() {
	activity.Register(PickUpOrderActivity)
}

// PickUpOrderActivity implements the pick-up order activity.
func PickUpOrderActivity(ctx context.Context, execution workflow.Execution, orderID string) (string, error) {
	return "", errors.New("not implemented")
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
