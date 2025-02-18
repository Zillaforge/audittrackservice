package eventrouter

import (
	cnt "AuditTrackService/constants"
	// atsCtl "AuditTrackService/controllers/atsconsumer"
	iamCtl "AuditTrackService/controllers/iamconsumer"
	eventConsumeCom "AuditTrackService/modules/eventconsume/common"
	"encoding/json"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/toolkits/tracer"
)

func IAMConsumerRouter(message any) {
	input := &eventConsumeCom.Data{}
	switch m := message.(type) {
	case string:
		if err := json.Unmarshal([]byte(m), input); err != nil {
			zap.L().With(
				zap.String(cnt.Server, "json.Unmarshal(...)"),
				zap.Any("payloadData", input),
			).Error(err.Error())
			return
		}
	default:
		return
	}

	requestID := tracer.EmptyRequestID
	if input.Metadata[cnt.RequestID] != requestID {
		requestID = input.Metadata[cnt.RequestID]
	}
	ctx := tracer.StartEntryContext(requestID)

	switch input.Action {
	case iamCtl.EventCreateProject:
		iamCtl.CreateProject(ctx, iamCtl.UnmarshalCreateProject(input))
	}
}

// func ATSConsumerRouter(message any) {
// 	input := &eventConsumeCom.Data{}
// 	switch m := message.(type) {
// 	case string:
// 		if err := json.Unmarshal([]byte(m), input); err != nil {
// 			zap.L().With(
// 				zap.String(cnt.Server, "json.Unmarshal(...)"),
// 				zap.Any("payloadData", input),
// 			).Error(err.Error())
// 			return
// 		}
// 	default:
// 		return
// 	}

// 	requestID := tracer.EmptyRequestID
// 	if input.Metadata[cnt.RequestID] != requestID {
// 		requestID = input.Metadata[cnt.RequestID]
// 	}
// 	ctx := tracer.StartEntryContext(requestID)

// 	switch input.Action {
// 	case atsCtl.EventSample:
// 		atsCtl.Sample(ctx, atsCtl.UnmarshalSample(input))
// 	}
// }
