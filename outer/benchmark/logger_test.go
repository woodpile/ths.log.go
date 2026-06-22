package benchmark

import (
	"testing"

	logger "gitee.com/woodpile/wgs.ths.log.go"
)

var loggerDbgTarget *logger.FakeTarget
var loggerErrTarget *logger.FakeTarget

var Formatter = logger.IFormatter(logger.DefaultFormatterSeparator)

func init() {
	// Formatter = logger.Formatter(logger.DefaultFormatterJson)

	loggerDbgTarget = &logger.FakeTarget{
		Level: logger.LevelDebug,
	}
	loggerErrTarget = &logger.FakeTarget{
		Level: logger.LevelError,
	}
}

func logShort(l *logger.Logger) {
	l.INF().Msg("Hello").Z()
}

func logMedium(l *logger.Logger) {
	l.INF().
		Pre("preA").
		Pre("preB").
		I("intA", 14333221).
		I("intB", 54365365).
		S("strA", "item_id_gold").
		S("strB", "item_id_diamond").
		Msg("Hello").
		Z()
}

func logLong(l *logger.Logger) {
	l.INF().
		Pre("preA").
		Pre("preB").
		I("intA", 14333221).
		I("intB", 54365365).
		I("intC", 14333221).
		U("uintA", 54365365).
		U("uintB", 14333221).
		U("uintC", 54365365).
		D("floatA", 14333221.0).
		D("floatB", 54365365.0).
		D("floatC", 14333221.0).
		D("floatD", 54365365.0).
		S("strA", "item_id_gold").
		S("strB", "item_id_diamond").
		S("strC", "item_id_diamond").
		S("strD", "item_id_diamond").
		S("strE", "item_id_diamond").
		S("strF", "item_id_diamond").
		S("strG", "item_id_diamond").
		Msg("Hello").
		Z()
}

func BenchmarkLoggerNormalShort(b *testing.B) {
	l, _ := logger.NewLogger(&logger.LoggerConfig{
		IgnoreStdout: true,
		Formatter:    Formatter,
	})
	l.AddTarget(loggerDbgTarget)
	for i := 0; i < b.N; i++ {
		logShort(l)
	}
}

func BenchmarkLoggerNormalMedium(b *testing.B) {
	l, _ := logger.NewLogger(&logger.LoggerConfig{
		IgnoreStdout: true,
		Formatter:    Formatter,
	})
	l.AddTarget(loggerDbgTarget)
	for i := 0; i < b.N; i++ {
		logMedium(l)
	}
}

func BenchmarkLoggerNormalLong(b *testing.B) {
	l, _ := logger.NewLogger(&logger.LoggerConfig{
		IgnoreStdout: true,
		Formatter:    Formatter,
	})
	l.AddTarget(loggerDbgTarget)
	for i := 0; i < b.N; i++ {
		logLong(l)
	}
}

func BenchmarkLoggerIgnoreByLevelShort(b *testing.B) {
	l, _ := logger.NewLogger(&logger.LoggerConfig{
		IgnoreStdout: true,
		Formatter:    Formatter,
	})
	l.Level = logger.LevelError
	l.AddTarget(loggerDbgTarget)
	loggerDbgTarget.PrintCnt = 0
	for i := 0; i < b.N; i++ {
		logShort(l)
	}
}

func BenchmarkLoggerIgnoreByLevelMedium(b *testing.B) {
	l, _ := logger.NewLogger(&logger.LoggerConfig{
		IgnoreStdout: true,
		Formatter:    Formatter,
	})
	l.Level = logger.LevelError
	l.AddTarget(loggerDbgTarget)
	for i := 0; i < b.N; i++ {
		logMedium(l)
	}
}

func BenchmarkLoggerIgnoreByLevelLong(b *testing.B) {
	l, _ := logger.NewLogger(&logger.LoggerConfig{
		IgnoreStdout: true,
		Formatter:    Formatter,
	})
	l.Level = logger.LevelError
	l.AddTarget(loggerDbgTarget)
	for i := 0; i < b.N; i++ {
		logLong(l)
	}
}

func BenchmarkLoggerIgnoreByTargetShort(b *testing.B) {
	l, _ := logger.NewLogger(&logger.LoggerConfig{
		IgnoreStdout: true,
		Formatter:    Formatter,
	})
	l.AddTarget(loggerErrTarget)
	for i := 0; i < b.N; i++ {
		logShort(l)
	}
}

func BenchmarkLoggerIgnoreByTargetMedium(b *testing.B) {
	l, _ := logger.NewLogger(&logger.LoggerConfig{
		IgnoreStdout: true,
		Formatter:    Formatter,
	})
	l.AddTarget(loggerErrTarget)
	for i := 0; i < b.N; i++ {
		logMedium(l)
	}
}

func BenchmarkLoggerIgnoreByTargetLong(b *testing.B) {
	l, _ := logger.NewLogger(&logger.LoggerConfig{
		IgnoreStdout: true,
		Formatter:    Formatter,
	})
	l.AddTarget(loggerErrTarget)
	for i := 0; i < b.N; i++ {
		logLong(l)
	}
}

func BenchmarkLoggerWithCodeLineShort(b *testing.B) {
	l, _ := logger.NewLogger(&logger.LoggerConfig{
		IgnoreStdout: true,
		Formatter:    Formatter,
		CodeLine:     true,
	})
	l.AddTarget(loggerDbgTarget)
	for i := 0; i < b.N; i++ {
		logShort(l)
	}
}

func BenchmarkLoggerWithCodeLineMedium(b *testing.B) {
	l, _ := logger.NewLogger(&logger.LoggerConfig{
		IgnoreStdout: true,
		Formatter:    Formatter,
		CodeLine:     true,
	})
	l.AddTarget(loggerDbgTarget)
	for i := 0; i < b.N; i++ {
		logMedium(l)
	}
}

func BenchmarkLoggerWithCodeLineLong(b *testing.B) {
	l, _ := logger.NewLogger(&logger.LoggerConfig{
		IgnoreStdout: true,
		Formatter:    Formatter,
		CodeLine:     true,
	})
	l.AddTarget(loggerDbgTarget)
	for i := 0; i < b.N; i++ {
		logLong(l)
	}
}

func BenchmarkLoggerWithCodeLineShortIgnoreByLevel(b *testing.B) {
	l, _ := logger.NewLogger(&logger.LoggerConfig{
		IgnoreStdout: true,
		Formatter:    Formatter,
		CodeLine:     true,
	})
	l.Level = logger.LevelError
	l.AddTarget(loggerDbgTarget)
	for i := 0; i < b.N; i++ {
		logShort(l)
	}
}
