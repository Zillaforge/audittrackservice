package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	// 1301xxxx: Admin HTTP Controller

	AdminControllerLogFileNotFoundErrCode      = 13010000
	AdminControllerLogFileNotFoundErrMsg       = "log file not found"
	AdminControllerSenderMalformedInputErrCode = 13010001
	AdminControllerSenderMalformedInputErrMsg  = "input format is invalid (%s)"
	AdminControllerPipelineNotFoundErrCode     = 13010002
	AdminControllerPipelineNotFoundErrMsg      = "pipeline not found"
)

var (
	// 1301xxxx: Admin HTTP Controller

	// 13010000(log file not found)
	AdminControllerLogFileNotFoundErr = tkErr.Error(AdminControllerLogFileNotFoundErrCode, AdminControllerLogFileNotFoundErrMsg)
	// 13010001(input format is invalid)
	AdminControllerSenderMalformedInputErr = tkErr.Error(AdminControllerSenderMalformedInputErrCode, AdminControllerSenderMalformedInputErrMsg)
	// 13010002(pipeline not found)
	AdminControllerPipelineNotFoundErr = tkErr.Error(AdminControllerPipelineNotFoundErrCode, AdminControllerPipelineNotFoundErrMsg)
)
