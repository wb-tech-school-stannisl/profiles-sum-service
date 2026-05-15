#!/bin/bash
# CPU and Memory Profiling Script

set -e

APP_PORT=8080
PPROF_PORT=6061
DURATION=30
OUTPUT_DIR="./profiles"

mkdir -p "$OUTPUT_DIR"

echo "=== Go HTTP API Profiling ==="
echo "Starting profiling for $DURATION seconds..."

# Start the server in background
echo "Starting server..."
go run ./cmd/server/main.go &
SERVER_PID=$!

# Wait for server to start
sleep 2

# Generate load
echo "Generating load..."
for i in {1..10}; do
  for j in {1..100}; do
    curl -s -X POST "http://localhost:$APP_PORT/api/v1/sum" \
      -H "Content-Type: application/json" \
      -d '{"a":'$i',"b":'$j'}' &
  done
  sleep 0.1
done
wait

# CPU Profile
echo "Capturing CPU profile..."
curl "http://localhost:$PPROF_PORT/debug/pprof/profile?seconds=$DURATION" -o "$OUTPUT_DIR/cpu_$(date +%s).prof"

# Memory Profile
echo "Capturing memory profile..."
curl "http://localhost:$PPROF_PORT/debug/pprof/heap" -o "$OUTPUT_DIR/mem_$(date +%s).prof"

# Goroutine Profile
echo "Capturing goroutine profile..."
curl "http://localhost:$PPROF_PORT/debug/pprof/goroutine" -o "$OUTPUT_DIR/goroutine_$(date +%s).prof"

# ThreadCreate Profile
echo "Capturing thread profile..."
curl "http://localhost:$PPROF_PORT/debug/pprof/threadcreate" -o "$OUTPUT_DIR/thread_$(date +%s).prof"

# Block Profile
echo "Capturing block profile..."
curl "http://localhost:$PPROF_PORT/debug/pprof/block" -o "$OUTPUT_DIR/block_$(date +%s).prof"

# Continue generating load while collecting trace
echo "Starting execution trace..."
curl "http://localhost:$PPROF_PORT/debug/pprof/trace?seconds=$DURATION" -o "$OUTPUT_DIR/trace_$(date +%s).trace"

# Generate more aggressive load for benchmark
echo "Running benchmark load..."
ab -n 10000 -c 100 -T 'application/json' -p <(echo '{"a":100,"b":200}') http://localhost:$APP_PORT/api/v1/sum || \
  hey -n 10000 -c 100 -m POST -T 'application/json' -p '{"a":100,"b":200}' http://localhost:$APP_PORT/api/v1/sum || \
  echo "Load test tools not available, skipping benchmark"

# Final profiles
echo "Capturing final memory profile..."
curl "http://localhost:$PPROF_PORT/debug/pprof/heap" -o "$OUTPUT_DIR/mem_final_$(date +%s).prof"

# Kill server
kill $SERVER_PID 2>/dev/null || true

echo ""
echo "=== Profiles saved to $OUTPUT_DIR ==="
echo "Analyze with: go tool pprof <profile_file>"
echo "View trace with: go tool trace <trace_file>"