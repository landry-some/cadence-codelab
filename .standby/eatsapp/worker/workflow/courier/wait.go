package courier

import (
	"errors"

	"go.uber.org/cadence/workflow"
	"go.uber.org/zap"
)

func waitForRestaurantPickupConfirmation(ctx workflow.Context, signalName string) error {
	// wait until it is time to dispatch a courier
	s := workflow.NewSelector(ctx)

	var signalVal string
	signalChan := workflow.GetSignalChannel(ctx, signalName)
	s.AddReceive(signalChan, func(c workflow.Channel, more bool) {
		c.Receive(ctx, &signalVal)
		workflow.GetLogger(ctx).Info("Received order status signal!", zap.String("value", signalVal))
	})
	s.Select(ctx)

	if len(signalVal) > 0 && signalVal != "ORDER_PICKED_UP" {
		workflow.GetLogger(ctx).Error("Recieved non-ready signal!", zap.String("Signal", signalVal))
		return errors.New("signalVal")
	}

	return nil
}
