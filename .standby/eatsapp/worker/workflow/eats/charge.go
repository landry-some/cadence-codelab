package eats

import (
	"time"

	"code.uber.internal/devexp/cadence-codelab/eatsapp/worker/activity/eats"
	"go.uber.org/cadence/workflow"
	"go.uber.org/zap"
)

func chargeOrder(ctx workflow.Context, orderID string) error {

	ao := workflow.ActivityOptions{
		ScheduleToStartTimeout: time.Minute * 5,
		StartToCloseTimeout:    time.Minute * 15,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	err := workflow.ExecuteActivity(ctx, eats.ChargeOrderActivity, orderID).Get(ctx, nil)
	if err != nil {
		workflow.GetLogger(ctx).Error("Failed to send order to restaurant", zap.Error(err))
		return err
	}

	return nil
}
