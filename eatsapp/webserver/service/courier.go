package service

import (
	"errors"
	"fmt"
	"net/http"

	"go.uber.org/cadence"
)

type (
	// JobStatus is the custom type to record status of a job
	JobStatus string

	// DeliveryJob is the struct storing metadata about a delivery job
	DeliveryJob struct {
		OrderID          string
		Status           JobStatus
		AcceptTaskToken  []byte
		PickupTaskToken  []byte
		CompletTaskToken []byte
	}

	// DeliveryQueue is the struct modeling the list of jobs to be delivered.
	DeliveryQueue struct {
		Jobs map[string]*DeliveryJob
	}

	// CourierService implements the handlers for requests
	// sent to the courier http service
	CourierService struct {
		client        cadence.Client
		DeliveryQueue DeliveryQueue
	}
)

const (
	djPending   JobStatus = "PENDING"
	djRejected            = "REJECTED"
	djAccepted            = "ACCEPTED"
	djPickedUp            = "PICKED_UP"
	djCompleted           = "COMPLETED"
)

// NewCourier returns a new instance of the CourierService object.
func NewCourier(c cadence.Client) *CourierService {
	return &CourierService{
		client: c,
		DeliveryQueue: DeliveryQueue{
			Jobs: make(map[string]*DeliveryJob),
		},
	}
}

func (h *CourierService) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		h.showJobs(w, r)
	case "POST":
		h.addJob(w, r)
	case "PATCH":
		h.updateJob(w, r)
	default:
		http.Error(w, "", http.StatusInternalServerError)
		return
	}
}

func (h *CourierService) showJobs(w http.ResponseWriter, r *http.Request) {
	ViewHandler(w, r, &h.DeliveryQueue)
}

func (h *CourierService) addJob(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	// create order object
	job := DeliveryJob{
		OrderID:         r.Form.Get("id"),
		AcceptTaskToken: []byte(r.Form.Get("task_token")),
		Status:          djPending,
	}

	// store order
	h.DeliveryQueue.Jobs[job.OrderID] = &job
	ViewHandler(w, r, &h.DeliveryQueue)
}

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

	switch action {
	case "accept":
		err := h.client.CompleteActivity(job.AcceptTaskToken, djAccepted, nil)
		if err != nil {
			job.Status = djRejected
		} else {
			job.Status = djAccepted
		}

	case "decline":
		h.client.CompleteActivity(job.AcceptTaskToken, djRejected, errors.New("Order rejected"))
		job.Status = djRejected

	case "picked_up":
		err := h.client.CompleteActivity(job.PickupTaskToken, djPickedUp, nil)
		if err != nil {
			fmt.Printf("%s", err)
		}
		job.Status = djPickedUp
	case "completed":
		err := h.client.CompleteActivity(job.CompletTaskToken, djCompleted, nil)
		if err != nil {
			fmt.Printf("%s", err)
		}
		job.Status = djCompleted
	case "p_token":
		job.PickupTaskToken = []byte(r.URL.Query().Get("task_token"))
	case "c_token":
		job.CompletTaskToken = []byte(r.URL.Query().Get("task_token"))
	}

	fmt.Fprintf(w, "%s", job)
}
