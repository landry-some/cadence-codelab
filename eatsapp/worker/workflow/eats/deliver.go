package eats

import (
	"code.uber.internal/devexp/cadence-codelab/eatsapp/worker/workflow/courier"
	"go.uber.org/cadence"
	"go.uber.org/zap"
	"time"
)

func deliverOrder(ctx cadence.Context, orderID string) error {
	cwo := cadence.ChildWorkflowOptions{
		// Do not specify WorkflowID if you want cadence to generate a unique ID for child execution
		WorkflowID:                   "DO_" + orderID,
		ExecutionStartToCloseTimeout: time.Minute * 30,
	}
	ctx = cadence.WithChildWorkflowOptions(ctx, cwo)

	err := cadence.ExecuteChildWorkflow(ctx, courier.OrderWorkflow, orderID).Get(ctx, nil)
	if err != nil {
		cadence.GetLogger(ctx).Error("DeliverOrder failed.", zap.Error(err))
		return err
	}

	return nil
}
