package pipeline

import (
	cnt "AuditTrackService/constants"
	"AuditTrackService/controllers/api"
	"AuditTrackService/modules/elasticsearch"
	"AuditTrackService/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type SetPipelineInput struct {
	Name      string
	WhiteList []interface{} `json:"whiteList"`
	_         struct{}
}

type SetPipelineOutput struct {
	_ struct{}
}

func SetPipeline(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &SetPipelineInput{
			Name: c.Param(cnt.ParamPipelineName),
		}
		output = &SetPipelineOutput{}
		err    error

		statusCode int = http.StatusOK
	)

	f := tracer.StartWithGinContext(c, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"output":     &output,
		"error":      &err,
		"statusCode": &statusCode,
	})

	if shouldBindJSONErr := c.ShouldBindJSON(input); shouldBindJSONErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "c.ShouldBindJSON(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("obj", input),
		).Error(shouldBindJSONErr.Error())
		statusCode = http.StatusBadRequest
		err = api.Malformed(shouldBindJSONErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	setPipelineInput := &elasticsearch.SetPipelineInput{
		Name:      input.Name,
		WhiteList: input.WhiteList,
	}
	if setPipelineErr := elasticsearch.SetPipeline(c, setPipelineInput); setPipelineErr != nil {
		if e, ok := tkErr.IsError(setPipelineErr); ok {
			switch e.Code() {
			case cnt.ESModulePipelineNotFoundErrCode:
				statusCode = http.StatusNotFound
				err = tkErr.New(cnt.AdminControllerPipelineNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "elasticsearch.SetPipeline(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", setPipelineInput),
		).Error(setPipelineErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	utility.ResponseWithType(c, http.StatusOK, output)
}
