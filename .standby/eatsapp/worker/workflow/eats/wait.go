package eats

import (
	"errors"
	"time"

	"go.uber.org/cadence/workflow"
	"go.uber.org/zap"
)

func waitForRestaurant(ctx workflow.Context, signalName string, eta time.Duration) error {

	// wait until it is time to dispatch a courier
	s := workflow.NewSelector(ctx)

	ctx1, cancel := workflow.WithCancel(ctx)
	etaTimer := workflow.NewTimer(ctx1, eta)
	s.AddFuture(etaTimer, func(f workflow.Future) {
		f.Get(ctx, nil)
	})

	var signalVal string
	signalChan := workflow.GetSignalChannel(ctx, signalName)
	s.AddReceive(signalChan, func(c workflow.Channel, more bool) {
		c.Receive(ctx, &signalVal)
		cancel()
		workflow.GetLogger(ctx).Info("Received order status signal!", zap.String("value", signalVal))
	})
	s.Select(ctx)

	if len(signalVal) > 0 && signalVal != "ORDER_READY" {
		workflow.GetLogger(ctx).Error("Recieved non-ready signal!", zap.String("Signal", signalVal))
		return errors.New("signalVal")
	}

	return nil
}
