package restaurant

import (
	common "code.uber.internal/devexp/cadence-codelab/eatsapp/webserver/service"
	"net/http"
)

func (h *RestaurantService) showOrders(w http.ResponseWriter, r *http.Request) {
	common.ViewHandler(w, r, &h.state)
}
