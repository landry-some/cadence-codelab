package workflow

import (
	"errors"
	"time"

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
	return errors.New("not implemented")
}
