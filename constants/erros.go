package constants

import "github.com/Zillaforge/toolkits/errors"

const (
	// 0x100: cmd, config, server
	ReadConfigFailedErrCode = 0x101
	ReadConfigFailedErrMsg  = "read config failed"
)

var (
	// 0x100: cmd, config, server
	ReadConfigFailedErr = errors.Error(ReadConfigFailedErrCode, ReadConfigFailedErrMsg)
)
