package elasticsearch

import (
	auth "AuditTrackService/authentication"
	authCom "AuditTrackService/authentication/common"
	cnt "AuditTrackService/constants"
	"AuditTrackService/modules/translation"
	"AuditTrackService/utility"
	"context"
	"net/http"

	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type SearchInput struct {
	Index    string
	Query    *Query
	Language string
	_        struct{}
}

type SearchOutput struct {
	Hits struct {
		Total struct {
			Value int `json:"value"`
		} `json:"total"`
		Hits []struct {
			Source struct {
				Action struct {
					ID          string `json:"id"`
					Message     string `json:"message"`
					Name        string `json:"name"`
					Time        string `json:"time"`
					DisplayName string `json:"displayName"`
				} `json:"action"`
				Meta struct {
					HostName             string `json:"hostName"`
					Latency              string `json:"latency"`
					Location             string `json:"location"`
					Method               string `json:"method"`
					Path                 string `json:"path"`
					RequestID            string `json:"requestID"`
					StatusCode           int    `json:"statusCode"`
					AvailabilityDistrict string `json:"ad"`
				} `json:"meta"`
				Project struct {
					ID string `json:"id"`
				} `json:"project"`
				Resource struct {
					ID   string `json:"id"`
					Name string `json:"name"`
				} `json:"resource"`
				SAATUser struct {
					ID string `json:"id"`
				} `json:"saatUser"`
				Service struct {
					ID          string `json:"id"`
					Name        string `json:"name"`
					DisplayName string `json:"displayName"`
				} `json:"service"`
				Source struct {
					IP string `json:"ip"`
				} `json:"source"`
				User struct {
					ID          string `json:"id"`
					DisplayName string `json:"displayName"`
				} `json:"user"`
			} `json:"_source"`
		} `json:"hits"`
		Sort []interface{} `json:"sort,omitempty"`
	} `json:"hits"`
	_ struct{}
}

func Search(ctx context.Context, input *SearchInput) (output *SearchOutput, err error) {
	var (
		funcName   = tkUtils.NameOfFunction().String()
		requestID  = utility.MustGetContextRequestID(ctx)
		statusCode = http.StatusCreated
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"output":     &output,
		"statusCode": &statusCode,
		"error":      &err,
	})

	output = &SearchOutput{}
	_es.retry = 0
RETRY:
	resp, err := _es.Req().
		SetPathParam("index", input.Index).
		SetBodyJsonMarshal(input.Query).
		SetSuccessResult(output).Get(searchURL)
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
	for i, hit := range output.Hits.Hits {
		// 翻譯 Action 的名稱
		output.Hits.Hits[i].Source.Action.DisplayName = translation.Convert(input.Language, hit.Source.Action.Name)
		// 翻譯 Service 的名稱
		output.Hits.Hits[i].Source.Service.DisplayName = translation.Convert(input.Language, hit.Source.Service.Name)
		// 取得使用者的 DisplayName
		getUserInput := &authCom.GetUserInput{
			ID:        hit.Source.User.ID,
			Cacheable: true,
		}
		getUserOutput, getUserErr := auth.Use().GetUser(ctx, getUserInput)
		if getUserErr != nil {
			zap.L().With(
				zap.String(cnt.Module, "auth.Use().GetUser(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", getUserInput),
			).Error(getUserErr.Error())
			continue
		}
		output.Hits.Hits[i].Source.User.DisplayName = getUserOutput.DisplayName
	}
	return output, nil
}
