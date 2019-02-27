package eats

import (
	"go.uber.org/zap"
	"time"

	"code.uber.internal/devexp/cadence-codelab/eatsapp/worker/workflow/restaurant"
	"go.uber.org/cadence/workflow"
)

func placeRestaurantOrder(ctx workflow.Context, orderID string, items []string) (time.Duration, error) {
	execution := workflow.GetInfo(ctx).WorkflowExecution
	childWorkflowOptions := workflow.ChildWorkflowOptions{
		WorkflowID:                   "PO_" + orderID,
		ExecutionStartToCloseTimeout: time.Minute * 30,
	}

	ctx = workflow.WithChildOptions(ctx, childWorkflowOptions)

	var eta time.Duration
	err := workflow.ExecuteChildWorkflow(ctx, restaurant.OrderWorkflow, execution.RunID, orderID, items).Get(ctx, &eta)

	if err != nil {
		workflow.GetLogger(ctx).Error("PlaceOrder failed.", zap.Error(err))
		return 0, err
	}
	return eta, nil
}
