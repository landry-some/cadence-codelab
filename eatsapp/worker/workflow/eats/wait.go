package eats

import (
	"errors"
	"go.uber.org/zap"
	"time"

	"go.uber.org/cadence/workflow"
)

func waitForRestaurant(ctx workflow.Context, signalName string, eta time.Duration) error {
	s := workflow.NewSelector(ctx)
	ctxWithCancel, cancel := workflow.WithCancel(ctx)
	etaTimer := workflow.NewTimer(ctxWithCancel, eta)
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
		workflow.GetLogger(ctx).Error("Received non-ready signal!", zap.String("Signal", signalVal))
		return errors.New("signalVal")
	}

	return nil
}
