package service

import (
	"errors"
	"fmt"
	"net/http"

	"go.uber.org/cadence"
)

type (

	// RestaurantService implements handlers for requests sent
	// to the restaurant http service
	RestaurantService struct {
		client cadence.Client
		state  RestaurantState
	}

	// RestaurantState models a restaurant order wheel.
	RestaurantState struct {
		menu   *Menu
		Orders map[string]*Order
	}

	// Order models a restaurant order.
	Order struct {
		ID           string
		RunID        string
		ShortID      string
		Items        []*Item
		TaskToken    []byte
		Status       OrderStatus
		ReadySignal  *SignalParam
		PickUpSignal *SignalParam
	}

	// OrderStatus is the type that represents the status of an eats order
	OrderStatus string
)

// Values representing order status.
const (
	OSPending   OrderStatus = "PENDING"
	OSRejected              = "REJECTED"
	OSPreparing             = "PREPARING"
	OSReady                 = "READY"
	OSSent                  = "SENT"
)

// NewRestaurant returns a new instance of the RestaurantService object.
func NewRestaurant(c cadence.Client, menuFile string) *RestaurantService {
	menu, err := NewMenu(menuFile)
	if err != nil {
		panic("error loading menu file")
	}
	return &RestaurantService{
		client: c,
		state: RestaurantState{
			menu:   menu,
			Orders: make(map[string]*Order),
		},
	}
}

func (h *RestaurantService) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		h.showOrders(w, r)
	case "POST":
		h.addOrder(w, r)
	case "PATCH":
		h.updateOrder(w, r)
	default:
		http.Error(w, "", http.StatusInternalServerError)
		return
	}
}

func (h *RestaurantService) GetMenu() *Menu {
	return h.state.menu
}

func (h *RestaurantService) showOrders(w http.ResponseWriter, r *http.Request) {
	ViewHandler(w, r, &h.state)
}

func (h *RestaurantService) addOrder(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	if len(r.Form["item"]) == 0 {
		http.Error(w, "Order constains no items!", http.StatusUnprocessableEntity)
		return
	}

	// create order object
	order := Order{
		ID:        r.Form.Get("id"),
		ShortID:   r.Form.Get("id"),
		TaskToken: []byte(r.Form.Get("task_token")),
		Status:    OSPending,
		ReadySignal: &SignalParam{
			WorkflowID: r.Form.Get("id"),
			RunID:      r.Form.Get("run_id"),
		},
	}
	for _, v := range r.Form["item"] {
		item, err := h.state.menu.GetItemByID(v)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		order.Items = append(order.Items, item)
	}

	// store order
	h.state.Orders[order.ID] = &order
	ViewHandler(w, r, &h.state)
}

func (h *RestaurantService) updateOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.URL.Query().Get("id")
	order, ok := h.state.Orders[orderID]
	if !ok {
		http.Error(w, "Order not found: "+orderID, http.StatusNotFound)
		return
	}

	action := r.URL.Query().Get("action")
	if len(action) == 0 {
		http.Error(w, "No update action specified! "+action, http.StatusUnprocessableEntity)
		return
	}

	switch action {
	case "accept":
		err := h.client.CompleteActivity(order.TaskToken, "ACCEPTED", nil)
		if err != nil {
			order.Status = OSRejected
		} else {
			order.Status = OSPreparing
		}

	case "decline":
		h.client.CompleteActivity(order.TaskToken, "REJECTED", errors.New("Order rejected"))
		order.Status = OSRejected

	case "ready":
		err := h.client.SignalWorkflow(order.ReadySignal.WorkflowID, order.ReadySignal.RunID, order.ID, "ORDER_READY")
		if err != nil {
			fmt.Printf("%s", err)
		}
		order.Status = OSReady
	case "sent":
		err := h.client.SignalWorkflow(order.PickUpSignal.WorkflowID, order.PickUpSignal.RunID, order.ID, "ORDER_PICKED_UP")
		if err != nil {
			fmt.Printf("%s", err)
		}
		order.Status = OSSent
	case "p_sig":
		order.PickUpSignal = getSignalParams(r)
	}

	fmt.Fprintf(w, "%+v", order)
}

func getSignalParams(r *http.Request) *SignalParam {
	return &SignalParam{
		WorkflowID: r.URL.Query().Get("workflow_id"),
		RunID:      r.URL.Query().Get("run_id"),
	}
}
