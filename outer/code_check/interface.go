package code_check

import (
	logger "gitee.com/woodpile/wgs.ths.log.go"
)

var CheckInterface_TargetStdout = logger.Target(&logger.TargetStdout{})
var CheckInterface_FormatterSeparator = logger.Formatter(&logger.FormatterSeparator{})
var CheckInterface_FormatterJson = logger.Formatter(&logger.FormatterJson{})
