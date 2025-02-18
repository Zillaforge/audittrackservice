package elasticsearch

import (
	cnt "AuditTrackService/constants"
	"fmt"
	"os"

	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
)

func InitPipeline() {
	pipelines := mviper.Get("elasticsearch.pipelines")
	if slicePipelines, ok := pipelines.([]interface{}); ok {
		for _, pipeline := range slicePipelines {
			mapPipeline, ok := pipeline.(map[string]interface{})
			if ok {
				if mapPipeline["name"] != nil && mapPipeline["white_list"] != nil {
					name, ok := mapPipeline["name"].(string)
					if !ok {
						continue
					}
					whiteList, ok := mapPipeline["white_list"].([]interface{})
					if !ok {
						continue
					}

					getPipelineInput := &GetPipelineInput{
						Name: name,
					}
					if _, getPipelineErr := GetPipeline(tracer.StartEntryContext(tracer.EmptyRequestID), getPipelineInput); getPipelineErr != nil {
						if e, ok := tkErr.IsError(getPipelineErr); ok {
							switch e.Code() {
							case cnt.ESModulePipelineNotFoundErrCode:
								setPipelineInput := &SetPipelineInput{
									Name:      name,
									WhiteList: whiteList,
								}
								if setPipelineErr := SetPipeline(tracer.StartEntryContext(tracer.EmptyRequestID), setPipelineInput); setPipelineErr != nil {
									zap.L().Error(setPipelineErr.Error())
									os.Exit(1)
								}
								zap.L().Info(fmt.Sprintf("ElasticSearch %s Pipeline initialization completed!", name))
								continue
							}
						}
						zap.L().Error(getPipelineErr.Error())
						os.Exit(1)
					}
				}
			}
		}
	}
}
