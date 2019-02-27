package restaurant

import (
	"context"
	"go.uber.org/zap"
	"net/http"
	"net/url"

	"go.uber.org/cadence/activity"
)

func init() {
	activity.Register(PlaceOrderActivity)
}

// PlaceOrderActivity implements of send order activity.
func PlaceOrderActivity(ctx context.Context, wfRunID string, orderID string, items []string) (string, error) {
	logger := activity.GetLogger(ctx)
	activityInfo := activity.GetInfo(ctx)

	err := sendOrder(wfRunID, orderID, items, string(activityInfo.TaskToken))
	if err != nil {
		logger.Info("Failed to send order.", zap.Error(err))
		return "", err
	}

	logger.Info("Successfully sent order.", zap.String("Order id", orderID), zap.Strings("Items", items))
	return "", activity.ErrResultPending
}

func sendOrder(wfRunID string, orderID string, items []string, taskToken string) error {
	formData := url.Values{}
	formData.Add("id", orderID)
	formData.Add("workflow_id", orderID)
	formData.Add("run_id", wfRunID)
	formData.Add("task_token", taskToken)
	for _, item := range items {
		formData.Add("item", item)
	}
	url := "http://localhost:8090/restaurant"
	_, err := http.PostForm(url, formData)
	if err != nil {
		return err
	}
	return nil
}
