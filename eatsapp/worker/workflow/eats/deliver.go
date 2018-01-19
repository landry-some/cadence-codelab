package eats

import (
	"time"

	"code.uber.internal/devexp/cadence-codelab/eatsapp/worker/workflow/courier"

	"go.uber.org/cadence/workflow"
	"go.uber.org/zap"
)

func deliverOrder(ctx workflow.Context, orderID string) error {
	cwo := workflow.ChildWorkflowOptions{
		// Do not specify WorkflowID if you want cadence to generate a unique ID for child execution
		WorkflowID:                   "DO_" + orderID,
		ExecutionStartToCloseTimeout: time.Minute * 30,
	}
	ctx = workflow.WithChildOptions(ctx, cwo)

	err := workflow.ExecuteChildWorkflow(ctx, courier.OrderWorkflow, orderID).Get(ctx, nil)
	if err != nil {
		workflow.GetLogger(ctx).Error("DeliverOrder failed.", zap.Error(err))
		return err
	}

	return nil
}
