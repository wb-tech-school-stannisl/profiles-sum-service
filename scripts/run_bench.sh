#!/bin/bash
# Benchmark Runner Script with benchstat comparison

set -e

echo "=== Go HTTP API Benchmark Suite ==="
echo ""

# Clean and build
echo "Building..."
go build -o ./bin/server ./cmd/server

# Run benchmarks with output
echo ""
echo "Running benchmarks..."
echo ""

BENCH_DIR="./bench_results"
mkdir -p "$BENCH_DIR"

# Run all benchmarks
echo "=== Benchmark Results ===" | tee "$BENCH_DIR/benchmark_$(date +%Y%m%d_%H%M%S).txt"

# Baseline benchmarks
go test -bench=. -benchmem -benchtime=3s ./cmd/bench/... 2>&1 | tee "$BENCH_DIR/baseline.txt"

# Run with different configurations
echo ""
echo "=== With CPU Profiling ===" | tee -a "$BENCH_DIR/benchmark_*.txt"
go test -bench=SumDirect -benchmem -benchtime=3s -cpuprofile="$BENCH_DIR/cpu.prof" ./cmd/bench/...

echo ""
echo "=== With Memory Profiling ===" | tee -a "$BENCH_DIR/benchmark_*.txt"
go test -bench=SumDirect -benchmem -benchtime=3s -memprofile="$BENCH_DIR/mem.prof" ./cmd/bench/...

echo ""
echo "=== With Trace ===" | tee -a "$BENCH_DIR/benchmark_*.txt"
go test -bench=SumDirect -benchmem -benchtime=3s -trace="$BENCH_DIR/trace.out" ./cmd/bench/...

echo ""
echo "Benchmarks completed!"
echo "Results saved to: $BENCH_DIR"

# If benchstat is available, compare with previous
if command -v benchstat &> /dev/null; then
  echo ""
  echo "=== Benchmark Comparison ==="
  for f in "$BENCH_DIR"/baseline*.txt; do
    if [ -f "$f" ]; then
      echo "File: $f"
      # Extract benchmark lines
    fi
  done
else
  echo ""
  echo "Install benchstat for comparison: go install golang.org/x/tools/cmd/benchstat@latest"
fi

# Analyze profiles if they exist
if [ -f "$BENCH_DIR/cpu.prof" ]; then
  echo ""
  echo "=== Top CPU Consumers ==="
  go tool pprof -text "$BENCH_DIR/cpu.prof" | head -20
fi

if [ -f "$BENCH_DIR/mem.prof" ]; then
  echo ""
  echo "=== Top Memory Consumers ==="
  go tool pprof -text "$BENCH_DIR/mem.prof" | head -20
fi