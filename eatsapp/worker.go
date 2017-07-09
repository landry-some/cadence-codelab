package main

import (
	"code.uber.internal/devexp/cadence-codelab/common"
	_ "code.uber.internal/devexp/cadence-codelab/eatsapp/activity/courier"
	_ "code.uber.internal/devexp/cadence-codelab/eatsapp/activity/eats"
	_ "code.uber.internal/devexp/cadence-codelab/eatsapp/activity/restaurant"
	_ "code.uber.internal/devexp/cadence-codelab/eatsapp/workflow/courier"
	_ "code.uber.internal/devexp/cadence-codelab/eatsapp/workflow/eats"
	_ "code.uber.internal/devexp/cadence-codelab/eatsapp/workflow/restaurant"
	"go.uber.org/cadence"
)

const (
	TaskListName = "cadence-bistro"
)

func main() {
	runtime := common.NewRuntime()
	// Configure worker options.
	workerOptions := cadence.WorkerOptions{
		MetricsScope: runtime.Scope,
		Logger:       runtime.Logger,
	}
	runtime.StartWorkers(runtime.Config.DomainName, TaskListName, workerOptions)
	select {}
}
