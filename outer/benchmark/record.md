# Benchmark record

## v0.1.0

### FormatterLine

```
goos: linux
goarch: amd64
pkg: gitee.com/woodpile/wgs.ths.log.go/outer/benchmark
cpu: 13th Gen Intel(R) Core(TM) i7-13700H
BenchmarkLoggerShort-20                         11206432               110.4 ns/op             0 B/op          0 allocs/op
BenchmarkLoggerMedium-20                         5323515               222.6 ns/op             0 B/op          0 allocs/op
BenchmarkLoggerLong-20                           2010760               606.5 ns/op             0 B/op          0 allocs/op
BenchmarkLoggerIgnoreByLevelShort-20            357584919                3.332 ns/op           0 B/op          0 allocs/op
BenchmarkLoggerIgnoreByLevelMedium-20           119813062               10.46 ns/op            0 B/op          0 allocs/op
BenchmarkLoggerIgnoreByLevelLong-20             48129516                26.53 ns/op            0 B/op          0 allocs/op
BenchmarkLoggerIgnoreByTargetShort-20           37811419                35.34 ns/op            0 B/op          0 allocs/op
BenchmarkLoggerIgnoreByTargetMedium-20          21169446                51.51 ns/op            0 B/op          0 allocs/op
BenchmarkLoggerIgnoreByTargetLong-20            13388090                95.12 ns/op            0 B/op          0 allocs/op
```

### FormatterJson

```
goos: linux
goarch: amd64
pkg: gitee.com/woodpile/wgs.ths.log.go/outer/benchmark
cpu: 13th Gen Intel(R) Core(TM) i7-13700H
BenchmarkLoggerShort-20                         10131351               122.3 ns/op             0 B/op          0 allocs/op
BenchmarkLoggerMedium-20                         4340043               260.1 ns/op             0 B/op          0 allocs/op
BenchmarkLoggerLong-20                           1756404               685.2 ns/op             0 B/op          0 allocs/op
BenchmarkLoggerIgnoreByLevelShort-20            374278012                3.150 ns/op           0 B/op          0 allocs/op
BenchmarkLoggerIgnoreByLevelMedium-20           100000000               10.60 ns/op            0 B/op          0 allocs/op
BenchmarkLoggerIgnoreByLevelLong-20             47216983                25.55 ns/op            0 B/op          0 allocs/op
BenchmarkLoggerIgnoreByTargetShort-20           38626074                33.14 ns/op            0 B/op          0 allocs/op
BenchmarkLoggerIgnoreByTargetMedium-20          22737990                50.14 ns/op            0 B/op          0 allocs/op
BenchmarkLoggerIgnoreByTargetLong-20            11687288                92.10 ns/op            0 B/op          0 allocs/op
```
