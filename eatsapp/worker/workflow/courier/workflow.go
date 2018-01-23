package courier

import (
	"time"

	"code.uber.internal/devexp/cadence-codelab/eatsapp/worker/activity/courier"

	"go.uber.org/cadence/workflow"
	"go.uber.org/zap"
)

func init() {
	workflow.Register(OrderWorkflow)
}

// OrderWorkflow implements the deliver order workflow.
func OrderWorkflow(ctx workflow.Context, orderID string) error {

	ao := workflow.ActivityOptions{
		ScheduleToStartTimeout: time.Minute * 5,
		StartToCloseTimeout:    time.Minute * 15,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	orderState := "Initialized"
	// setup query handler for query type "state"
	err := workflow.SetQueryHandler(ctx, "state", func(input []byte) (string, error) {
		return orderState, nil
	})
	if err != nil {
		workflow.GetLogger(ctx).Info("SetQueryHandler failed: " + err.Error())
		return err
	}

	orderState = "Sending dispatch"

	for {
		err := workflow.ExecuteActivity(ctx, courier.DispatchCourierActivity, orderID).Get(ctx, nil)
		if err != nil {
			workflow.GetLogger(ctx).Error("Failed to dispatch courier", zap.Error(err))
			continue
		}
		break
	}

	orderState = "Dispatch accepted by courier"
	execution := workflow.GetInfo(ctx).WorkflowExecution
	err = workflow.ExecuteActivity(ctx, courier.PickUpOrderActivity, execution, orderID).Get(ctx, nil)
	if err != nil {
		workflow.GetLogger(ctx).Error("Failed to pick up order from restaurant", zap.Error(err))
		return err
	}

	orderState = "Waiting for restaurant to acknowledge pickup"
	err = waitForRestaurantPickupConfirmation(ctx, orderID)
	if err != nil {
		workflow.GetLogger(ctx).Error("Failed to confirm pickup with restaurant", zap.Error(err))
		return err
	}

	orderState = "In transit"
	err = workflow.ExecuteActivity(ctx, courier.DeliverOrderActivity, orderID).Get(ctx, nil)
	if err != nil {
		workflow.GetLogger(ctx).Error("Failed to complete delivery", zap.Error(err))
		return err
	}

	orderState = "Delivered"
	return nil
}
