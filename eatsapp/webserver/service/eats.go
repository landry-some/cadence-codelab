package service

import (
	"fmt"
	"net/http"
	"reflect"
	"runtime"
	"strings"
	"time"

	"code.uber.internal/devexp/cadence-codelab/eatsapp/webserver/model"
	"code.uber.internal/devexp/cadence-codelab/eatsapp/webserver/transform"
	"code.uber.internal/devexp/cadence-codelab/eatsapp/workflow/eats"

	"go.uber.org/cadence"
	s "go.uber.org/cadence/.gen/go/shared"
)

type (
	// SignalParam stores the value needed to send a signal to a workflow.
	SignalParam struct {
		WorkflowID string
		RunID      string
	}

	// EatsService implements the handler for requests sent
	// to the Eats http service
	EatsService struct {
		menu   *Menu
		client cadence.Client
	}

	// EatsOrderListPage models the data to be displayed in response to
	// GET requests to the Eats service.
	EatsOrderListPage struct {
		ShowOrderExistError bool
		Orders              *s.ListOpenWorkflowExecutionsResponse
	}
)

const (
	cadenceTaskList = "cadence-bistro"
)

// NewEats returns a new EatsService instance
func NewEats(c cadence.Client, menu *Menu) *EatsService {
	return &EatsService{
		client: c,
		menu:   menu,
	}
}

func (h *EatsService) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		h.show(w, r)
	case "POST":
		h.create(w, r)
	default:
		http.Error(w, "", http.StatusInternalServerError)
		return
	}
}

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

func (h *EatsService) show(w http.ResponseWriter, r *http.Request) {
	orderID := r.URL.Query().Get("id")
	runID := r.URL.Query().Get("run_id")

	if len(orderID) == 0 || len(runID) == 0 {
		err := h.listOrders(w, r)
		if err != nil {
			return
		}
	} else {
		err := h.showOrder(w, r, orderID, runID)
		if err != nil {
			return
		}
	}
}

func (h *EatsService) listOrders(w http.ResponseWriter, r *http.Request) error {
	startTime := time.Now().Add(-10 * time.Hour).UnixNano()
	latestTime := time.Now().Add(time.Minute).UnixNano()
	workflowType := runtime.FuncForPC(reflect.ValueOf(eats.OrderWorkflow).Pointer()).Name()
	req := s.ListOpenWorkflowExecutionsRequest{
		StartTimeFilter: &s.StartTimeFilter{
			EarliestTime: &startTime,
			LatestTime:   &latestTime,
		},
		TypeFilter: &s.WorkflowTypeFilter{
			Name: &workflowType,
		},
	}
	page := EatsOrderListPage{
		ShowOrderExistError: (r.URL.Query().Get("error") == "order_exist"),
	}

	var err error
	page.Orders, err = h.client.ListOpenWorkflow(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return err
	}

	return ViewHandler(w, r, page)
}

func (h *EatsService) showOrder(
	w http.ResponseWriter, r *http.Request, orderID string, runID string) error {
	data, err := h.processExecution(orderID, runID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return err
	}

	return ViewHandler(w, r, *data)
}

func (h *EatsService) processExecution(workflowID string, runID string) (*model.TaskGroup, error) {
	tf := transform.NewTaskGroupExecution(h.client)
	return tf.Transform(workflowID, runID)
}
