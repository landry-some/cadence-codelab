package activity

import (
	"context"

	"go.uber.org/cadence/activity"
)

// init registers the activity with the cadence library
func init() {
	activity.Register(Helloworld)
}

// HelloWorld is the implementation helloworld activity
func Helloworld(ctx context.Context, name string) (string, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("helloworld activity started")
	return "Hello " + name + "!", nil
}
