package iamconsumer

import (
	"AuditTrackService/logger"
	ecCom "AuditTrackService/modules/eventconsume/common"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"

	iamPB "pegasus-cloud.com/aes/pegasusiamclient/pb"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func UnmarshalCreateProject(input *ecCom.Data) (output *iamPB.ProjectInfo) {
	output = &iamPB.ProjectInfo{}
	if input.Request != nil {
		switch v := input.Request.(type) {
		case map[string]interface{}:
			if v["ID"] != nil {
				if id, ok := v["ID"].(string); ok {
					output.ID = id
				}
			}
		case string:
			// 暫時只支援 gRPC EventPublish 記錄 EventLog
			decodedData, _ := base64.StdEncoding.DecodeString(v)
			json.Unmarshal(decodedData, output)
			logger.Use().Info(fmt.Sprintf("%s | %s | %s | %s",
				input.Metadata[tracer.RequestID],
				"FromIAM",
				input.Action,
				decodedData,
			))
		}
	}
	return output
}

func CreateProject(ctx context.Context, input *iamPB.ProjectInfo) {
	var (
		funcName = tkUtils.NameOfFunction().String()
		// requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	// _, f := tracer.StartWithContext(ctx, funcName)
	defer f(
		tracer.Attributes{
			"input": &input,
		},
	)
}
