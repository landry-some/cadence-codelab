package eats

import (
	"net/http"

	common "code.uber.internal/devexp/cadence-codelab/eatsapp/webserver/service"
	s "go.uber.org/cadence/.gen/go/shared"
	"go.uber.org/cadence/client"
)

type (
	// EatsService implements the handler for requests sent
	// to the Eats http service
	EatsService struct {
		menu   *common.Menu
		client client.Client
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

// NewService returns a new EatsService instance
func NewService(c client.Client, menu *common.Menu) *EatsService {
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
