package atsconsumer

// import (
// 	"AuditTrackService/logger"
// 	ecCom "AuditTrackService/modules/eventconsume/common"
// 	"context"
// 	"encoding/base64"
// 	"encoding/json"
// 	"fmt"

// 	"go.uber.org/zap"
// 	atsPB "pegasus-cloud.com/aes/audittrackserviceclient/pb"
// 	"pegasus-cloud.com/aes/toolkits/tracer"
// 	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
// )

// func UnmarshalSample(input *ecCom.Data) (output *atsPB.SampleInput) {
// 	output = &atsPB.SampleInput{}
// 	if input.Response != nil {
// 		switch v := input.Response.(type) {
// 		case string:
// 			decodedData, _ := base64.StdEncoding.DecodeString(v)
// 			//lint:ignore SA9005 ...
// 			json.Unmarshal(decodedData, output)
// 			logger.Use().Info(fmt.Sprintf("%s | %s | %s | %s",
// 				input.Metadata[tracer.RequestID],
// 				"FromATS",
// 				input.Action,
// 				decodedData,
// 			))
// 		default:
// 		}
// 	}
// 	return output
// }

// 收到來自 Redis 的 gRPC:Sample 時，執行
// func Sample(ctx context.Context, input *atsPB.SampleInput) {
// 	zap.L().Info(fmt.Sprintf("Received %s event", EventSample))
// 	var (
// 		funcName = tkUtils.NameOfFunction().String()
// 		// requestID = utility.MustGetContextRequestID(ctx)
// 	)

// 	_, f := tracer.StartWithContext(ctx, funcName)
// 	defer f(
// 		tracer.Attributes{
// 			"input": &input,
// 		},
// 	)
// }
