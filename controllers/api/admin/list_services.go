package admin

import (
	cnt "AuditTrackService/constants"
	"AuditTrackService/modules/elasticsearch"
	util "AuditTrackService/utility"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type ListServicesInput struct {
	_ struct{}
}

type ListServicesOutput struct {
	Services []string `json:"services"`
	_        struct{}
}

func ListServices(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = util.MustGetContextRequestID(c)

		input  = &ListServicesInput{}
		output = &ListServicesOutput{}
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

	// 呼叫 Elasticsearch API 取得當前所有的 Indices
	getIndicesOutput, getIndicesErr := elasticsearch.GetIndices(c, &elasticsearch.GetIndicesInput{})
	if getIndicesErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "elasticsearch.GetIndices(...)"),
			zap.String(cnt.RequestID, requestID),
		).Error(getIndicesErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		util.ResponseWithType(c, statusCode, err)
		return
	}

	// 透過 Regular Express 方式取得 Index 中的 Service Name
	re := regexp.MustCompile(`\.ds-accesslog-([^-]+)-\d{4}\.\d{2}\.\d{2}-\d+`)
	serviceMap := make(map[string]bool)
	for _, index := range getIndicesOutput.Indices {
		match := re.FindStringSubmatch(index.Name)
		if len(match) == 2 {
			serviceMap[match[1]] = true
		}
	}

	for service := range serviceMap {
		output.Services = append(output.Services, service)
	}
	util.ResponseWithType(c, http.StatusOK, output)
}
