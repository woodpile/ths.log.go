package benchmark

import (
	"strconv"
	"testing"
)

func doTypeSwitch(v interface{}) interface{} {
	switch v.(type) {
	case int64:
		return int64(1)
	case uint64:
		return uint64(2)
	case float64:
		return float64(3)
	case string:
		return "4"
	default:
		return nil
	}
}

func doTypeInt64(v int64) int64 {
	return int64(1)
}

func doTypeUint64(v uint64) uint64 {
	return uint64(2)
}

func doTypeFloat64(v float64) float64 {
	return float64(3)
}

func doTypeString(v string) string {
	return "4"
}

func BenchmarkStdTypeSwitch(b *testing.B) {
	vs := []interface{}{
		int64(1),
		uint64(2),
		float64(3),
		"4",
	}
	for i := 0; i < b.N; i++ {
		for _, v := range vs {
			doTypeSwitch(v)
		}
	}
}

func BenchmarkStdTypeCall(b *testing.B) {
	v0 := int64(1)
	v1 := uint64(2)
	v2 := float64(3)
	v3 := "4"
	for i := 0; i < b.N; i++ {
		doTypeInt64(v0)
		doTypeUint64(v1)
		doTypeFloat64(v2)
		doTypeString(v3)
	}
}

func doTypeSwitchString(v interface{}) string {
	switch v := v.(type) {
	case int64:
		return strconv.FormatInt(v, 10)
	case uint64:
		return strconv.FormatUint(v, 10)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case string:
		return v
	}
	return ""
}

func doTypeInt64String(v int64) string {
	return strconv.FormatInt(v, 10)
}

func doTypeUint64String(v uint64) string {
	return strconv.FormatUint(v, 10)
}

func doTypeFloat64String(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func doTypeStringString(v string) string {
	return v
}

func BenchmarkStdTypeSwitchString(b *testing.B) {
	vs := []interface{}{
		int64(1),
		uint64(2),
		float64(3),
		"4",
	}
	for i := 0; i < b.N; i++ {
		for _, v := range vs {
			doTypeSwitchString(v)
		}
	}
}

func BenchmarkStdTypeCallString(b *testing.B) {
	v0 := int64(1)
	v1 := uint64(2)
	v2 := float64(3)
	v3 := "4"
	for i := 0; i < b.N; i++ {
		doTypeInt64String(v0)
		doTypeUint64String(v1)
		doTypeFloat64String(v2)
		doTypeStringString(v3)
	}
}
