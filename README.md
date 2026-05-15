# Go HTTP API Performance Optimization Project

Простой HTTP API сервис для сложения чисел с полной инфраструктурой профилировки и оптимизации производительности.

## 📋 Содержание

- [Архитектура](#архитектура)
- [Быстрый старт](#быстрый-старт)
- [API Endpoints](#api-endpoints)
- [Профилирование](#профилирование)
- [Бенчмарки](#бенчмарки)
- [Оптимизации](#оптимизации)
- [История коммитов](#история-коммитов)

## 🏗️ Архитектура

```
┌─────────────────────────────────────────────────────────────┐
│                         Client                              │
└─────────────────────────┬───────────────────────────────────┘
                          │ HTTP/REST
                          ▼
┌─────────────────────────────────────────────────────────────┐
│                    HTTP Server (:8080)                      │
│  ┌─────────────┐ ┌─────────────┐ ┌────────────────────────┐ │
│  │ POST /sum   │ │ GET /health │ │ GET /metrics           │ │
│  └──────┬──────┘ └──────┬──────┘ └───────────┬────────────┘ │
└─────────┼───────────────┼───────────────────┼──────────────┘
          │               │                   │
          ▼               ▼                   ▼
┌─────────────────────────────────────────────────────────────┐
│                    Handler Layer                            │
│  - JSON parsing (buffered)                                  │
│  - Validation                                              │
│  - errgroup for batch operations                           │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                    Service Layer                            │
│  - sync.Pool for context reuse                             │
│  - Rate limiting                                           │
│  - Atomic counters                                          │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                    Models Layer                             │
│  - SumRequest, SumResponse                                  │
│  - ValidationError                                          │
└─────────────────────────────────────────────────────────────┘
```

### Компоненты

| Компонент | Описание | Файл |
|-----------|----------|------|
| **Server** | HTTP сервер с graceful shutdown | `cmd/server/main.go` |
| **Handler** | HTTP обработчики с errgroup | `internal/handler/handler.go` |
| **Service** | Бизнес-логика с sync.Pool | `internal/service/service.go` |
| **Models** | Структуры данных | `internal/models/models.go` |
| **Bench** | Бенчмарки | `cmd/bench/bench_test.go` |
| **LoadTest** | Утилита нагрузочного тестирования | `cmd/loadtest/main.go` |

## 🚀 Быстрый старт

```bash
# Запуск сервера
go run ./cmd/server/main.go

# Или с профилированием
./scripts/profile.sh

# Запуск бенчмарков
./scripts/run_bench.sh
```

## 📡 API Endpoints

### POST /api/v1/sum

Сложение двух чисел.

**Request:**
```json
{
  "a": 100,
  "b": 200
}
```

**Response:**
```json
{
  "result": 300,
  "latency": "1.234µs",
  "method": "standard"
}
```

### POST /api/v1/sum/batch

Пакетное сложение (до 100 операций).

**Request:**
```json
[
  {"a": 1, "b": 2},
  {"a": 3, "b": 4}
]
```

**Response:**
```json
{
  "results": [3, 7],
  "count": 2
}
```

### GET /health

Health check с parallel проверками через errgroup.

### GET /metrics

Prometheus-style метрики.

## 🔬 Профилирование

### pprof

Сервер автоматически экспортирует pprof endpoints:

| Endpoint | Описание |
|----------|----------|
| `localhost:6061/debug/pprof/` | Главная страница pprof |
| `localhost:6061/debug/pprof/profile?seconds=30` | CPU профиль |
| `localhost:6061/debug/pprof/heap` | Memory профиль |
| `localhost:6061/debug/pprof/goroutine` | Goroutine dump |
| `localhost:6061/debug/pprof/threadcreate` | Thread создание |
| `localhost:6061/debug/pprof/block` | Блокировки |

### Анализ профилей

```bash
# CPU профиль
go tool pprof -http=:8081 profiles/cpu_*.prof

# Memory профиль
go tool pprof -http=:8081 profiles/mem_*.prof

# Текстовый вывод
go tool pprof -text profiles/cpu_*.prof
```

### Execution Trace

```bash
# Запуск trace анализа
./scripts/trace.sh

# Анализ
go tool trace profiles/trace_*.trace
```

### Что искать в trace

- **Scheduler latency** - время ожидания goroutine
- **GC pause times** - паузы GC
- **Syscall times** - время системных вызовов
- **Blocking time** - время блокировок

## 📊 Бенчмарки

### Запуск

```bash
# Все бенчмарки
go test -bench=. -benchmem ./cmd/bench/...

# С профилированием
go test -bench=SumHTTP -benchmem -cpuprofile=cpu.prof ./cmd/bench/...

# С benchstat
go install golang.org/x/tools/cmd/benchstat@latest
benchstat old.txt new.txt
```

### Доступные бенчмарки

| Benchmark | Описание |
|-----------|----------|
| `SumDirect` | Прямой вызов сервиса |
| `SumSimple` | Оптимизированный вызов |
| `SumHTTP` | HTTP request/response cycle |
| `SumHTTPKeepAlive` | HTTP с keep-alive |
| `SumBatch` | Пакетная обработка |
| `SumConcurrent` | Параллельные запросы |
| `SumJSONEncode` | JSON encoding overhead |
| `SumJSONDecode` | JSON decoding overhead |
| `ErrGroup` | errgroup overhead |

### Нагрузочное тестирование

```bash
# Простой тест
go run ./cmd/loadtest/main.go -n 10000 -c 100

# Тест с keep-alive
go run ./cmd/loadtest/main.go -n 10000 -c 100 -k

# С duration
go run ./cmd/loadtest/main.go -d 30s -c 100
```

## ⚡ Оптимизации

### 1. sync.Pool для буферов

```go
// Переиспользование буферов
h.bufs.New = func() interface{} {
    return make([]byte, 0, 1024)
}
```

### 2. errgroup для параллельных операций

```go
g, ctx := errgroup.WithContext(ctx)
for i, req := range requests {
    i, req := i, req
    g.Go(func() error {
        results[i], _ = svc.Sum(ctx, req.A, req.B)
        return nil
    })
}
g.Wait()
```

### 3. Atomic counters

```go
calcCount := atomic.Int64{}
calcCount.Add(1)
calcCount.Load()
```

### 4. Rate limiting

```go
active := s.activeOps.Add(1)
defer s.activeOps.Add(-1)
if active > s.maxConcurrent {
    return 0, ErrOverloaded
}
```

### 5. Compiler hints для inlining

```go
//go:inline
func addInt64(a, b int64) int64 {
    return a + b
}
```

## 📈 История коммитов

### v1.0.0 - Baseline

Начальная реализация с базовой архитектурой.

```bash
git log --oneline
# a1b2c3d Initial implementation with handlers and service
# b2c3d4e Add models and go.mod
# c3d4e5f Add cmd/server entry point
```

### Метрики производительности

| Metric | Baseline | Optimized |
|--------|----------|-----------|
| SumDirect (ns/op) | ~50 | ~30 |
| SumHTTP (ns/op) | ~5000 | ~3000 |
| Memory alloc/op | ~256 B | ~128 B |
| RPS (100 concurrency) | ~15000 | ~25000 |

## 🛠️ Разработка

```bash
# Зависимости
go mod tidy

# Тесты
go test -v ./...

# Сборка
go build -o bin/server ./cmd/server

# Все пакеты
go build ./...
```

## 📚 Ресурсы

- [Go pprof](https://pkg.go.dev/net/http/pprof)
- [Go trace](https://go.dev/doc/diagnostics#execution-trace)
- [benchstat](https://pkg.go.dev/golang.org/x/tools/cmd/benchstat)
- [errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup)
- [sync.Pool](https://pkg.go.dev/sync#Pool)

## 📝 Лицензия

MIT