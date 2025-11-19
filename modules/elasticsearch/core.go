package elasticsearch

import (
	cnt "AuditTrackService/constants"
	"AuditTrackService/logger"
	"AuditTrackService/utility"
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/imroc/req/v3"
	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
)

var _es *elasticsearch

// Elasticsearch ...
type elasticsearch struct {
	// i 表示當前使用第幾個 host
	i int
	// retry 表示重新嘗試次數
	retry  int
	hosts  []string
	Client *req.Client
}

func Init() {
	_es = &elasticsearch{
		i:     0,
		retry: 0,
		hosts: make([]string, 0),
	}
	_es.hosts = append(_es.hosts, mviper.GetStringSlice("elasticsearch.hosts")...)
}

func GetES() *elasticsearch {
	if _es.i > len(_es.hosts)-1 {
		_es.i = 0
	}
	_es.Client = newReqClient(_es.hosts[_es.i])
	_es.i++
	return _es
}

func newReqClient(host string) *req.Client {
	c := req.NewClient().
		SetLogger(logger.HttpLogger()).
		SetTimeout(time.Duration(mviper.GetInt("elasticsearch.timeout"))*time.Second).
		SetBaseURL(host).
		SetCommonContentType(JsonType).
		EnableInsecureSkipVerify().
		SetCommonBasicAuth(mviper.GetString("elasticsearch.account"), mviper.GetString("elasticsearch.password"))

	if mviper.GetString("AuditTrackService.logger.system_log.mode") == "debug" {
		c.EnableDebugLog()
	}
	zap.L().Info(fmt.Sprintf("Use elasticsearch host: %s", host))

	return c
}

func (es *elasticsearch) Req() *req.Request {
	return GetES().Client.R()
}

func (es *elasticsearch) errorHandler(ctx context.Context, resp *req.Response, e error) (err error) {
	return es.errorHandlerIdempotent(ctx, resp, e, []int{})
}

func (es *elasticsearch) errorHandlerIdempotent(ctx context.Context, resp *req.Response, e error, skipCodes []int) (err error) {
	requestID := utility.MustGetContextRequestID(ctx)

	if e != nil {
		err = tkErr.New(cnt.ModuleInternalServerErr).WithInner(e)
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.Any("queryParams", resp.Request.QueryParams),
			zap.Any("body", resp.Request.GetBody),
		).Error(err.Error())
		return
	}

	for _, code := range skipCodes {
		if code == resp.StatusCode {
			zap.L().With(
				zap.String(cnt.RequestID, requestID),
				zap.String("method", resp.Request.Method),
				zap.String("path", resp.Request.URL.Path),
				zap.Int("idempotentCode", resp.StatusCode),
				zap.String("response body", resp.String()),
			).Warn("this request is idempotent")
			return
		}
	}
	// No such index
	if resp.StatusCode == http.StatusNotFound && strings.Contains(resp.String(), "no such index") {
		err = tkErr.New(cnt.ESModuleNoSuchIndexErr, resp.StatusCode).WithInner(fmt.Errorf(resp.String()))
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.Int("http status code", resp.StatusCode),
			zap.String("response body", resp.String()),
		).Error("no such index")
		return
	}
	// HTTP status not into code >= 200 and <= 299
	if !resp.IsSuccessState() {
		err = tkErr.New(cnt.ESModuleNonSuccessStatusErr, resp.StatusCode).WithInner(fmt.Errorf(resp.String()))
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.Int("http status code", resp.StatusCode),
			zap.String("response body", resp.String()),
		).Error("HTTP status not into code >= 200 and <= 299")
		return
	}
	return
}
