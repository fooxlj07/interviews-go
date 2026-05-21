# golang_refactor

A set of Go refactoring exercises used as mock interview practice. Each file contains working but deliberately flawed code. The goal is to identify and fix the issues without being told where they are.

## Running tests

```
go test ./...
```

## Structure

### Root package — themed exercises

Each file targets a specific topic. The code compiles and may partially work, but contains anti-patterns described in `notes.txt`.

| File | Topic |
|------|-------|
| `http_exercise.go` | HTTP client, context propagation, log-once |
| `db_exercise.go` | database/sql, connection pool, error wrapping |
| `concurrency_exercise.go` | sync.Map, singleflight, context cancellation |
| `worker_exercise.go` | worker pool, buffered channels, timeout |
| `middleware_exercise.go` | HTTP middleware, atomic counter, auth injection |
| `config_exercise.go` | env-var config loading |
| `error_exercise.go` | sentinel errors, `%w` vs `%v`, `errors.Is`/`errors.As` |

### Subdirectories — kata exercises

Each subdirectory is a self-contained package with a source file and test file. The kata starts in a messy state and is refactored toward the patterns in `notes.txt`.

| Directory | Kata | Key pattern |
|-----------|------|-------------|
| `gildedrose/` | Gilded Rose | `Updater` interface per item type |
| `tenniskata/` | Tennis | `Score` interface per game state |
| `bowling/` | Bowling | `Frame` interface per frame type |
| `notification/` | Notification | `Sender` interface, SOLID principles |
| `goroutine1/` | Single goroutine + channel | one goroutine, one result via channel |
| `goroutineN/` | Fan-out | N goroutines, collect all results, ordered via index |
| `goroutineCtx/` | Fan-out + cancellation | context cancellation, partial results |
| `fanout/` | Fan-out with struct results | combines goroutineN + goroutineCtx patterns |
| `pipeline/` | Channel pipeline | three stages, close to signal done, ctx propagation |
| `semaphore/` | Semaphore | limit concurrency via buffered channel token bucket |

## Learning progression

The goroutine exercises build on each other in order:
1. `goroutine1` — basic goroutine + channel
2. `goroutineN` — fan-out, collect N results
3. `goroutineCtx` — add context cancellation
4. `fanout` — combine all patterns with struct results
5. `pipeline` — multi-stage pipeline with close and ctx propagation
6. `semaphore` — throttle concurrency with buffered channel

## Reference

`notes.txt` — running list of Go patterns, pitfalls, and rules covered by the exercises. Add to it after each new topic is understood.
