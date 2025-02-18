package tasks

import "go.uber.org/zap"

func scheduledTaskSample() (err error) {
	zap.L().Info("I'm a scheduled task sample")
	return nil
}
