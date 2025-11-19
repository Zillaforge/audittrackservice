package admin

import (
	cnt "AuditTrackService/constants"
	"AuditTrackService/controllers/api"
	"AuditTrackService/modules/elasticsearch"
	util "AuditTrackService/utility"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type ListLogsInput struct {
	Service  string   `form:"service"`
	Offset   int      `form:"offset"`
	Limit    int      `form:"limit"`
	Where    []string `form:"where"`
	Language string   `form:"language"`
	From     string   `form:"from"`
	To       string   `form:"to"`
	OP       string   `form:"op"`
	_        struct{}
}

type ListLogsOutput struct {
	AccessLogs []interface{} `json:"accessLogs"`
	Total      int           `json:"total"`
	_          struct{}
}

func ListLogs(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = util.MustGetContextRequestID(c)

		input  = &ListLogsInput{}
		output = &ListLogsOutput{}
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

	if shouldBindQueryErr := c.ShouldBindQuery(input); shouldBindQueryErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "c.ShouldBindQuery(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("obj", input),
		).Error(shouldBindQueryErr.Error())
		statusCode = http.StatusBadRequest
		err = api.Malformed(shouldBindQueryErr)
		util.ResponseWithType(c, statusCode, err)
		return
	}

	if input.Limit == 0 {
		input.Limit = 1000
	}
	searchInput := &elasticsearch.SearchInput{
		Index: input.Service,
		Query: &elasticsearch.Query{
			From: input.Offset,
			Size: input.Limit,
			SortArray: []elasticsearch.Sort{
				{
					ActionTime: "desc",
				},
			},
		},
		Language: input.Language,
	}
	for _, condition := range input.Where {
		splitCondition := strings.SplitN(condition, "=", 2)
		searchInput.Query.Query.Bool.Filters = append(searchInput.Query.Query.Bool.Filters,
			elasticsearch.QueryItem{
				Match: map[string]string{splitCondition[0]: splitCondition[1]},
			},
		)
	}
	// 若 op 為空字串，則只顯示 user 相關的紀錄
	// 若不為空字串，則顯示該 op 的相關紀錄
	if input.OP != "" {
		searchInput.Query.Query.Bool.Filters = append(searchInput.Query.Query.Bool.Filters,
			elasticsearch.QueryItem{
				Wildcard: map[string]string{"action.name": fmt.Sprintf("%s:*", input.OP)},
			},
		)
	} else {
		searchInput.Query.Query.Bool.Filters = append(searchInput.Query.Query.Bool.Filters,
			elasticsearch.QueryItem{
				Wildcard: map[string]string{"action.name": "user:*"},
			},
		)
	}
	// input.From 或 input.To 不為空，則加入時間區間篩選條件
	if input.From != "" || input.To != "" {
		searchInput.Query.Query.Bool.Filters = append(searchInput.Query.Query.Bool.Filters,
			elasticsearch.QueryItem{
				Range: map[string]elasticsearch.ESRange{cnt.ESQueryActionTime: {GTE: input.From, LTE: input.To}},
			})
	}
	// 篩選 show_on_portal = true
	searchInput.Query.Query.Bool.Filters = append(searchInput.Query.Query.Bool.Filters,
		elasticsearch.QueryItem{
			Match: map[string]string{"show_on_portal": "true"},
		},
	)

	searchOutput, searchErr := elasticsearch.Search(c, searchInput)
	if searchErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "elasticsearch.GetES().Search(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", searchInput),
		).Error(searchErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		util.ResponseWithType(c, statusCode, err)
		return
	}
	for _, log := range searchOutput.Hits.Hits {
		output.AccessLogs = append(output.AccessLogs, log.Source)
	}
	output.Total = searchOutput.Hits.Total.Value
	util.ResponseWithType(c, http.StatusOK, output)
}
