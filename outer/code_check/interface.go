package code_check

import (
	logger "gitee.com/woodpile/wgs.ths.log.go"
)

var CheckInterface_TargetStdout = logger.Target(&logger.TargetStdout{})
var CheckInterface_FormatterSeparator = logger.IFormatter(&logger.FormatterSeparator{})
var CheckInterface_FormatterJson = logger.IFormatter(&logger.FormatterJson{})
