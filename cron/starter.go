package main

import (
	"time"

	"code.uber.internal/devexp/cadence-codelab/common"
	"code.uber.internal/devexp/cadence-codelab/cron/workflow"
	"go.uber.org/cadence/client"
)

func main() {

	runtime := common.NewRuntime()

	workflowOptions := client.StartWorkflowOptions{
		TaskList:                        "cron-decider",
		ExecutionStartToCloseTimeout:    24 * time.Hour,
		DecisionTaskStartToCloseTimeout: 20 * time.Minute,
	}

	schedule := &workflow.CronSchedule{
		Count:      5,
		Frequency:  2 * time.Minute,
		Hostgroups: []string{"hostgroup-1", "hostgroup-2"},
	}

	runtime.StartWorkflow(workflowOptions, workflow.Cron, schedule)
}
