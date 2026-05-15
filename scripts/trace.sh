#!/bin/bash
# Execution Trace Analysis Script

set -e

DURATION=10
OUTPUT_DIR="./profiles"

mkdir -p "$OUTPUT_DIR"

echo "=== Go Execution Trace Analysis ==="

# Start server with trace enabled
echo "Starting server with tracing..."
go run -trace="$OUTPUT_DIR/trace_$(date +%s).trace" ./cmd/server/main.go &
SERVER_PID=$!

sleep 2

# Generate load for tracing
echo "Generating load during trace..."
for i in {1..50}; do
  curl -s -X POST "http://localhost:8080/api/v1/sum" \
    -H "Content-Type: application/json" \
    -d '{"a":'$i',"b":'$((i*2))'}' &
done
wait

# Wait for trace collection
sleep 5

# Kill server
kill $SERVER_PID 2>/dev/null || true

echo ""
echo "=== Trace collected ==="
echo "Analyze with: go tool trace $OUTPUT_DIR/trace_*.trace"
echo ""
echo "Key metrics to look for:"
echo "  - Scheduler latency"
echo "  - GC pause times"
echo "  - Goroutine blocking"
echo "  - Syscall times"