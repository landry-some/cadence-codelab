package courier

import (
	"context"
	"net/http"
	"net/url"

	"go.uber.org/zap"

	"go.uber.org/cadence/activity"
)

func init() {
	activity.Register(DispatchCourierActivity)
}

// DispatchCourierActivity implements the dispatch courier activity.
func DispatchCourierActivity(ctx context.Context, orderID string) (string, error) {
	logger := activity.GetLogger(ctx)
	activityInfo := activity.GetInfo(ctx)

	err := dispatch(orderID, string(activityInfo.TaskToken))
	if err != nil {
		logger.Info("Failed to send order to courier", zap.Error(err))
		return "", err
	}

	logger.Info("Successfully sent order to courier.", zap.String("Order ID", orderID))
	return "", activity.ErrResultPending
}

func dispatch(orderID string, taskToken string) error {
	formData := url.Values{}
	formData.Add("id", orderID)
	formData.Add("task_token", taskToken)

	url := "http://localhost:8090/courier"
	_, err := http.PostForm(url, formData)
	if err != nil {
		return err
	}

	return nil
}
