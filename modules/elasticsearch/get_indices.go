package elasticsearch

import (
	cnt "AuditTrackService/constants"
	"AuditTrackService/utility"
	"context"
	"net/http"

	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type GetIndicesInput struct {
	_ struct{}
}

type GetIndicesOutput struct {
	Indices []struct {
		Name string `json:"index"`
	}
	_ struct{}
}

/*
GetIndices 回傳所有的 Indices

errors:
- 16000000(internal server error)
*/
func GetIndices(ctx context.Context, input *GetIndicesInput) (output *GetIndicesOutput, err error) {
	var (
		funcName   = tkUtils.NameOfFunction().String()
		requestID  = utility.MustGetContextRequestID(ctx)
		statusCode = http.StatusOK
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"output":     &output,
		"statusCode": &statusCode,
		"error":      &err,
	})

	output = &GetIndicesOutput{}
	_es.retry = 0
RETRY:
	resp, err := _es.Req().
		SetSuccessResult(&output.Indices).Get(indicesURL)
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
			return nil, tkErr.New(cnt.ModuleInternalServerErr)
		}
	}
	return output, nil
}
