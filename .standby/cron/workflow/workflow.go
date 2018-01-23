package workflow

import (
	"time"

	"code.uber.internal/devexp/cadence-codelab/cron/activity"
	"go.uber.org/cadence/workflow"
	"go.uber.org/zap"
)

type (
	CronSchedule struct {
		Count      int           // total number of jobs to schedule
		Frequency  time.Duration // frequency at which to schedule jobs
		Hostgroups []string      // schedule a job for each one of these hostgroup
	}
)

const maxJobsPerLoop = 1

func init() {
	workflow.Register(Cron)
}

// Cron implements the Cron workflow
func Cron(ctx workflow.Context, schedule *CronSchedule) error {

	workflow.GetLogger(ctx).Info("Cron started", zap.Int("Count", schedule.Count),
		zap.Duration("frequency", schedule.Frequency), zap.Strings("groups", schedule.Hostgroups))

	activityCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		ScheduleToStartTimeout: time.Minute,
		StartToCloseTimeout:    10 * time.Minute,
		HeartbeatTimeout:       time.Minute,
	})

	return runScheduler(ctx, activityCtx, schedule)
}

// runScheduler runs the cron scheduler
func runScheduler(ctx workflow.Context, activityCtx workflow.Context, schedule *CronSchedule) error {

	var loopCount int

	for schedule.Count > 0 && loopCount < maxJobsPerLoop {

		futures := make([]workflow.Future, len(schedule.Hostgroups))

		for i, hg := range schedule.Hostgroups {
			// create a child context to route this activity
			// task to a specific task list
			childCtx := workflow.WithTaskList(activityCtx, hg)
			futures[i] = workflow.ExecuteActivity(childCtx, activity.Cron)
		}

		workflow.GetLogger(ctx).Info("Waiting for activities to complete")

		for _, future := range futures {
			err := future.Get(ctx, nil)
			if err != nil {
				workflow.GetLogger(ctx).Error("cron job failed", zap.Error(err))
			}
		}

		loopCount++
		schedule.Count--
		time.Sleep(schedule.Frequency)
	}

	if schedule.Count == 0 {
		workflow.GetLogger(ctx).Info("Cron workflow completed")
		return nil
	}

	// ContinueAsNew workflow to limit the history size
	ctx = workflow.WithExecutionStartToCloseTimeout(ctx, 24*time.Hour)
	ctx = workflow.WithWorkflowTaskStartToCloseTimeout(ctx, 20*time.Minute)
	return workflow.NewContinueAsNewError(ctx, Cron, schedule)
}
