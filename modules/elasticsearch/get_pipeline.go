package elasticsearch

import (
	cnt "AuditTrackService/constants"
	"AuditTrackService/utility"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type GetPipelineInput struct {
	Name string
	_    struct{}
}

type GetPipelineOutput struct {
	WhiteList []string `json:"white_list"`
	_         struct{}
}

/*
GetPipeline 回傳指定名稱的 Pipeline 的白名單

errors:
- 16000000(internal server error)
- 16010002(pipeline not found)
*/
func GetPipeline(ctx context.Context, input *GetPipelineInput) (output *GetPipelineOutput, err error) {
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

	output = &GetPipelineOutput{}
	getPipelineResp := make(map[string]interface{})
	_es.retry = 0
RETRY:
	resp, err := _es.Req().
		SetPathParam("name", input.Name).
		SetSuccessResult(&getPipelineResp).Get(pipelineURL)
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
	if len(getPipelineResp) == 0 {
		return nil, tkErr.New(cnt.ESModulePipelineNotFoundErr)
	}
	p, ok := getPipelineResp[input.Name].(map[string]interface{})
	if !ok {
		return nil, tkErr.New(cnt.ESModulePipelineNotFoundErr)
	}

	bytePipeline, marshalErr := json.Marshal(p)
	if marshalErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "json.Marshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("v", p),
		).Error(marshalErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(marshalErr)
	}

	pipeline := &Pipeline{}
	if unmarshalErr := json.Unmarshal(bytePipeline, pipeline); unmarshalErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "json.Unmarshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("data", string(bytePipeline)),
		).Error(unmarshalErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(unmarshalErr)
	}
	for _, processor := range pipeline.Processors {
		actions := strings.Split(processor.Set.If, "||")
		for _, action := range actions {
			action = strings.TrimSpace(action)
			output.WhiteList = append(output.WhiteList, strings.Trim(strings.TrimPrefix(action, fmt.Sprintf("%s == ", actionPipelineKey)), "'"))
		}
	}
	return output, nil
}
