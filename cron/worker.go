package main

import (
	"fmt"

	_ "code.uber.internal/devexp/cadence-codelab/cron/activity"
	_ "code.uber.internal/devexp/cadence-codelab/cron/workflow"
)

const (
	decisionTaskList   = "cron-decider"
	hostgroup1TaskList = "hostgroup-1"
	hostgroup2TaskList = "hostgroup-2"
)

func main() {
	fmt.Println("Not implemented")
}
