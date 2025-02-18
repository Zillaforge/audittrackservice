package logger

import (
	"fmt"

	"go.uber.org/zap"
)

var logger = &HttpClientLogger{}

type HttpClientLogger struct{}

func (l *HttpClientLogger) Errorf(format string, v ...interface{}) {
	zap.L().Error(fmt.Sprintf(format, v...))
}
func (l *HttpClientLogger) Warnf(format string, v ...interface{}) {
	zap.L().Warn(fmt.Sprintf(format, v...))
}
func (l *HttpClientLogger) Infof(format string, v ...interface{}) {
	zap.L().Info(fmt.Sprintf(format, v...))
}
func (l *HttpClientLogger) Debugf(format string, v ...interface{}) {
	zap.L().Debug(fmt.Sprintf(format, v...))
}

func HttpLogger() *HttpClientLogger { return logger }
