package tasks

import (
	"fmt"

	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/scheduler"
)

func InitSchedulerTasks() {
	{
		/*
			週期性執行 Scheduled Task Sample，預設每分鐘皆會執行。
		*/
		task := scheduler.CreateSchedulerV2(mviper.GetString("AuditTrackServiceScheduler.tasks.scheduled_task_sample"))
		if err := task.Time().Do(scheduledTaskSample); err != nil {
			panic(fmt.Sprintf(
				"start scheduledTaskSample(cronExp: %s) failed: %s",
				mviper.GetString("AuditTrackServiceScheduler.tasks.scheduled_task_sample"),
				err.Error()))
		}
		task.Start()
	}
}
