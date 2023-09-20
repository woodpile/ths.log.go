package logger

var DefaultGlobalLevel = LevelDebug
var DefaultLogger *Logger
var DefaultTargetStdout = &TargetStdout{}
var GlobalSwitch = makeSwitch()

var DefaultContextPool = IContextPool(newContextPool(256))

var DefaultFormatterJson = &FormatterJson{}

var DefaultFormatterSeparator = &FormatterSeparator{
	Separator:   "|",
	KVSeparator: "=",
}

func init() {
	//TODO..

	//为ContextPool预准备一些context
	cl := make([]*Context, 0, 64)
	for i := 0; i < DefaultContextPool.PoolSize() && i < 64; i++ {
		cl = append(cl, DefaultContextPool.Get())
	}
	for _, ctx := range cl {
		ctx.release()
	}
}
