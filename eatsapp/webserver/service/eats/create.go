package eats

import (
	"code.uber.internal/devexp/cadence-codelab/eatsapp/worker/workflow/eats"
	"fmt"
	"go.uber.org/cadence"
	"net/http"
	"strings"
	"time"
)

func (h *EatsService) create(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	if len(r.Form["item-id"]) == 0 {
		http.Error(w, "Order constains no items!", http.StatusUnprocessableEntity)
		return
	}

	orderID := fmt.Sprintf("EO-USR-JOE-%v", time.Now().Unix())

	workflowOptions := cadence.StartWorkflowOptions{
		ID:                              orderID,
		TaskList:                        cadenceTaskList,
		ExecutionStartToCloseTimeout:    10 * time.Minute,
		DecisionTaskStartToCloseTimeout: 10 * time.Minute,
	}
	execution, err := h.client.StartWorkflow(
		workflowOptions, eats.OrderWorkflow, orderID, r.Form["item-id"])
	if err != nil {
		if strings.HasPrefix(err.Error(), "WorkflowExecutionAlreadyStartedError") {
			http.Redirect(w, r, "/eats-orders?error=order_exist", http.StatusFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	url := fmt.Sprintf("/eats-orders?id=%s&run_id=%s&page=eats-order-status", execution.ID, execution.RunID)
	http.Redirect(w, r, url, http.StatusFound)
}
