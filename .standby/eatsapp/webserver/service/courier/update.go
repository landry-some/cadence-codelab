package courier

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

func (h *CourierService) updateJob(w http.ResponseWriter, r *http.Request) {
	jobID := r.URL.Query().Get("id")
	job, ok := h.DeliveryQueue.Jobs[jobID]
	if !ok {
		http.Error(w, "Order not found: "+jobID, http.StatusNotFound)
		return
	}

	action := r.URL.Query().Get("action")
	if len(action) == 0 {
		http.Error(w, "No update action specified! "+action, http.StatusUnprocessableEntity)
		return
	}

	h.handleAction(r, job, action)
	fmt.Fprintf(w, "%s", job)
}

// handleAction takes the action corresponding to the specified action type
func (h *CourierService) handleAction(r *http.Request, job *DeliveryJob, action string) {
	switch action {
	case "accept":
		err := h.client.CompleteActivity(context.Background(), job.AcceptTaskToken, djAccepted, nil)
		if err != nil {
			job.Status = djRejected
		} else {
			job.Status = djAccepted
		}

	case "decline":
		h.client.CompleteActivity(context.Background(), job.AcceptTaskToken, djRejected, errors.New("Order rejected"))
		job.Status = djRejected

	case "picked_up":
		err := h.client.CompleteActivity(context.Background(), job.PickupTaskToken, djPickedUp, nil)
		if err != nil {
			fmt.Printf("%s", err)
		}
		job.Status = djPickedUp
	case "completed":
		err := h.client.CompleteActivity(context.Background(), job.CompletTaskToken, djCompleted, nil)
		if err != nil {
			fmt.Printf("%s", err)
		}
		job.Status = djCompleted

	case "p_token":
		job.PickupTaskToken = []byte(r.URL.Query().Get("task_token"))

	case "c_token":
		job.CompletTaskToken = []byte(r.URL.Query().Get("task_token"))
	}
}
