package eats

import (
	"code.uber.internal/devexp/cadence-codelab/eatsapp/worker/activity/eats"
	"go.uber.org/cadence/workflow"
	"go.uber.org/zap"
	"time"
)

func chargeOrder(ctx workflow.Context, orderID string) error {
	activityOptions := workflow.ActivityOptions{
		ScheduleToStartTimeout: time.Minute * 5,
		ScheduleToCloseTimeout: time.Minute * 15,
	}
	ctx = workflow.WithActivityOptions(ctx, activityOptions)

	err := workflow.ExecuteActivity(ctx, eats.ChargeOrderActivity, orderID).Get(ctx, nil)
	if err != nil {
		workflow.GetLogger(ctx).Error("Failed to send order to restaurant", zap.Error(err))
	}

	return nil
}
