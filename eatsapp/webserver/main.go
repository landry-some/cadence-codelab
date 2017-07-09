package main

import (
	"fmt"
	"net/http"

	"code.uber.internal/devexp/cadence-codelab/common"
	"code.uber.internal/devexp/cadence-codelab/eatsapp/webserver/service"
	"code.uber.internal/devexp/cadence-codelab/eatsapp/webserver/service/courier"
	"code.uber.internal/devexp/cadence-codelab/eatsapp/webserver/service/eats"
	"code.uber.internal/devexp/cadence-codelab/eatsapp/webserver/service/restaurant"
)

func main() {

	runtime := common.NewRuntime()
	workflowClient, err := runtime.Builder.BuildCadenceClient()
	if err != nil {
		panic(err)
	}

	service.LoadTemplates()

	restaurant := restaurant.NewService(workflowClient, "eatsapp/webserver/assets/data/menu.yaml")

	http.Handle("/restaurant", restaurant)
	http.Handle("/courier", courier.NewService(workflowClient))
	http.Handle("/eats-orders", eats.NewService(workflowClient, restaurant.GetMenu()))
	http.Handle("/", http.FileServer(http.Dir(".")))

	http.HandleFunc("/eats-menu", func(w http.ResponseWriter, r *http.Request) {
		service.ViewHandler(w, r, restaurant.GetMenu())
	})
	// setup & start server
	http.HandleFunc("/bistro", func(w http.ResponseWriter, r *http.Request) {
		service.ViewHandler(w, r, nil)
	})

	fmt.Println("Starting Webserver")
	http.ListenAndServe(":8090", nil)
}
