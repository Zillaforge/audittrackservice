package pipeline

import (
	cnt "AuditTrackService/constants"
	"AuditTrackService/modules/elasticsearch"
	"AuditTrackService/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type GetPipelineInput struct {
	Name string
	_    struct{}
}

type GetPipelineOutput struct {
	WhiteList []string `json:"whiteList"`
	_         struct{}
}

func GetPipeline(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &GetPipelineInput{
			Name: c.Param(cnt.ParamPipelineName),
		}
		output = &GetPipelineOutput{}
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

	getPipelineInput := &elasticsearch.GetPipelineInput{
		Name: input.Name,
	}
	getPipelineOutput, getPipelineErr := elasticsearch.GetPipeline(c, getPipelineInput)
	if getPipelineErr != nil {
		if e, ok := tkErr.IsError(getPipelineErr); ok {
			switch e.Code() {
			case cnt.ESModulePipelineNotFoundErrCode:
				statusCode = http.StatusNotFound
				err = tkErr.New(cnt.AdminControllerPipelineNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "elasticsearch.GetPipeline(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getPipelineInput),
		).Error(getPipelineErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}
	output.WhiteList = getPipelineOutput.WhiteList
	utility.ResponseWithType(c, http.StatusOK, output)
}
