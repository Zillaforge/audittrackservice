package elasticsearch

import (
	cnt "AuditTrackService/constants"
	"AuditTrackService/utility"
	"context"
	"fmt"
	"net/http"

	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type SetPipelineInput struct {
	Name      string
	WhiteList []interface{}
	_         struct{}
}

/*
SetPipeline 設定指定名稱的 Pipeline 的白名單

errors:
- 16000000(internal server error)
- 16010002(pipeline not found)
*/
func SetPipeline(ctx context.Context, input *SetPipelineInput) (err error) {
	var (
		funcName   = tkUtils.NameOfFunction().String()
		requestID  = utility.MustGetContextRequestID(ctx)
		statusCode = http.StatusOK
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"statusCode": &statusCode,
		"error":      &err,
	})

	pipeline := &Pipeline{}
	i := ""
	for index, actionName := range input.WhiteList {
		if index == 0 {
			i = fmt.Sprintf("%s == '%s'", actionPipelineKey, actionName)
		} else {
			i += fmt.Sprintf("|| %s == '%s'", actionPipelineKey, actionName)
		}
	}
	pipeline.Processors = append(pipeline.Processors, Processor{
		Set: Set{
			If:       i,
			Field:    ShowOnPortal,
			Value:    true,
			Override: false,
		},
	})
	pipeline.OnFailure = append(pipeline.OnFailure, OnFailure{
		Set: Set{
			Field: onFailureSetField,
			Value: onFailureSetValue,
		},
	})

	_es.retry = 0
RETRY:
	resp, err := _es.Req().
		// SetBodyBytes(bytePipeline).
		SetBody(pipeline).
		SetPathParam("name", input.Name).Put(pipelineURL)
	if err != nil {
		if _es.retry < len(_es.hosts)-1 {
			_es.retry++
			goto RETRY
		}
		if errorHandlerErr := _es.errorHandler(ctx, resp, err); err != nil {
			zap.L().With(
				zap.String(cnt.Module, "es.errorHandler(...)"),
				zap.String(cnt.RequestID, requestID),
			).Error(errorHandlerErr.Error())
			return tkErr.New(cnt.ModuleInternalServerErr)
		}
	}
	return nil
}
