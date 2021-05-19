package main

import (
	"code.uber.internal/devexp/cadence-codelab/common"
	"code.uber.internal/devexp/cadence-codelab/helloworld/workflow"
	"go.uber.org/cadence/worker"
)

func main() {
	runtime := common.NewRuntime()
	// Configure worker options.
	workerOptions := worker.Options{
		MetricsScope: runtime.Scope,
		Logger:       runtime.Logger,
	}
	runtime.StartWorkers(runtime.Config.DomainName, workflow.TaskListName, workerOptions)
	select {}
}
