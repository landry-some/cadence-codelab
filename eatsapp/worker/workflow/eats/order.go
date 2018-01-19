package eats

import (
	"time"

	"code.uber.internal/devexp/cadence-codelab/eatsapp/worker/workflow/restaurant"

	"go.uber.org/cadence/workflow"
	"go.uber.org/zap"
)

func placeRestaurantOrder(ctx workflow.Context, orderID string, items []string) (time.Duration, error) {
	execution := workflow.GetInfo(ctx).WorkflowExecution

	cwo := workflow.ChildWorkflowOptions{
		// Do not specify WorkflowID if you want cadence to generate a unique ID for child execution
		WorkflowID:                   "PO_" + orderID,
		ExecutionStartToCloseTimeout: time.Minute * 30,
	}

	ctx = workflow.WithChildOptions(ctx, cwo)

	var eta time.Duration
	err := workflow.ExecuteChildWorkflow(ctx, restaurant.OrderWorkflow, execution.RunID, orderID, items).Get(ctx, &eta)
	if err != nil {
		workflow.GetLogger(ctx).Error("PlaceOrder failed.", zap.Error(err))
		return 0, err
	}

	return eta, nil
}
