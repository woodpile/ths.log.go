P_MEMPROFILE="-memprofile mem.out"
# P_MEMPROFILE=""
P_CPUPROFILE="-cpuprofile cpu.out"
# P_CPUPROFILE=""

go test -bench "BenchmarkLogger*" -benchmem ${P_MEMPROFILE} ${P_CPUPROFILE}

# go tool pprof -http="127.0.0.1:8080" mem.out
