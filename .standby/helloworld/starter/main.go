package main

import (
	"time"

	"code.uber.internal/devexp/cadence-codelab/common"
	"code.uber.internal/devexp/cadence-codelab/helloworld/workflow"
	"github.com/pborman/uuid"
	"go.uber.org/cadence/client"
)

func main() {
	workflowOptions := client.StartWorkflowOptions{
		ID:                              "helloworld_" + uuid.New(),
		TaskList:                        workflow.TaskListName,
		ExecutionStartToCloseTimeout:    time.Minute,
		DecisionTaskStartToCloseTimeout: time.Minute,
	}
	// runtime is a helper routine for this codelab
	runtime := common.NewRuntime()
	runtime.StartWorkflow(workflowOptions, workflow.HelloWorld, "Cadence")
}
