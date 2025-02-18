package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	// 1500xxxx: Storage

	StorageInternalServerErrCode = 15000000
	StorageInternalServerErrMsg  = "internal server error"
)

var (
	// 1500xxxx: Storage

	// 15000000(internal server error)
	StorageInternalServerErr = tkErr.Error(StorageInternalServerErrCode, StorageInternalServerErrMsg)
)
