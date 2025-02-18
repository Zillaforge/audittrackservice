package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	// 1601xxxx: ES Module

	ESModuleNoSuchIndexErrCode      = 16010000
	ESModuleNoSuchIndexErrMsg       = "no such index"
	ESModuleNonSuccessStatusErrCode = 16010001
	ESModuleNonSuccessStatusErrMsg  = "elasticsearch api not success, status(%d)"
	ESModulePipelineNotFoundErrCode = 16010002
	ESModulePipelineNotFoundErrMsg  = "pipeline not found"
)

var (
	// 1601xxxx: ES Module

	// 16010000(no such index)
	ESModuleNoSuchIndexErr = tkErr.Error(ESModuleNoSuchIndexErrCode, ESModuleNoSuchIndexErrMsg)
	// 16010001(elasticsearch api not success, status(%d))
	ESModuleNonSuccessStatusErr = tkErr.Error(ESModuleNonSuccessStatusErrCode, ESModuleNonSuccessStatusErrMsg)
	// 16010002(pipeline not found)
	ESModulePipelineNotFoundErr = tkErr.Error(ESModulePipelineNotFoundErrCode, ESModulePipelineNotFoundErrMsg)
)
