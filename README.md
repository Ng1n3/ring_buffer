# Generic Ring Buffer in Go

A generic, fixed-capacity ring buffer implemented in Go using Go generics and slice-based storage.

This project explores efficient bounded data structures, memory reuse, allocation-free writes, and the performance characteristics of ring buffers compared with Go's buffered channels and a conventional slice-based queue.

## Project Objectives

The goal is to build a reusable generic ring buffer with predictable memory usage and efficient insertion and retrieval operations.

### Requirements

- [x] Fixed-size storage
- [x] Zero heap allocations on the write path
- [x] Generic implementation using Go generics
- [x] Support for overwrite and non-overwrite modes
- [x] Runtime overwrite configuration
- [x] Slice-based implementation
- [ ] Unsafe-based implementation

## Features

- **Generic:** Supports any Go type through `RingBuffer[T any]`.
- **Fixed capacity:** Storage is allocated during initialization.
- **Overwrite mode:** Automatically discards the oldest item when full.
- **Non-overwrite mode:** Rejects new items when full.
- **Memory efficient:** Reuses its preallocated backing array.
- **Batch reads:** Retrieves all unread items in insertion order.
- **Zero-allocation writes:** Insertion does not allocate additional heap memory.

## Installation

Clone the repository:

```bash
git clone <repository-url>
cd <repository-directory>
```

## Usage

### Initialize a Ring Buffer

```go
rb := New[int](1024, true)
```

The constructor accepts:

- `size`: Maximum number of elements.
- `overwrite`: Whether to discard the oldest element when the buffer is full.

### Insert Elements

```go
rb.Insert(10)
rb.Insert(20)
rb.Insert(30)
```

`Insert` returns a boolean indicating whether the insertion succeeded.

In overwrite mode, inserting into a full buffer replaces the oldest unread element.

In non-overwrite mode, insertion fails when the buffer is full.

### Read Elements

```go
values := rb.Read()

fmt.Println(values) // [10 20 30]
```

`Read()` returns all unread elements in their logical insertion order and empties the buffer.

### Inspect Buffer State

```go
rb.Len()       // Number of unread elements
rb.Cap()       // Maximum capacity
rb.Full()      // Whether the buffer is full
rb.Empty()     // Whether the buffer is empty
```

### Change Overwrite Mode

```go
rb.SetOverwrite(true)
```

Overwrite behavior can be changed at runtime.

## Implementation

The current implementation uses a preallocated slice as its underlying storage.

Two indices manage the circular behavior:

- `nextRead`: Points to the oldest unread element.
- `nextWrite`: Points to the next available write position.

The indices wrap around using modulo arithmetic:

```go
index = (index + 1) % capacity
```

This allows the buffer to reuse its backing array without shifting existing elements.

The implementation maintains a count of unread elements to distinguish between empty and full states.

## Benchmarking

The project benchmarks the ring buffer against two alternatives:

1. Go's buffered channel.
2. A conventional slice-based queue.

The benchmarks measure insertion and draining performance, along with memory allocations.

### Running Benchmarks

Run all benchmarks:

```bash
go test -run=^$ -bench=. -benchmem
```

Run read benchmarks five times:

```bash
go test -run=^$ -bench=BenchmarkReadDrain -benchmem -count=5
```

Run insertion benchmarks:

```bash
go test -run=^$ -bench='Benchmark(Insert|NonOverwrite)$' -benchmem
```

### Current Benchmark Results

Hardware:

- CPU: 13th Gen Intel Core i7-1365U
- Architecture: amd64
- OS: Linux

#### Write Performance

Initial benchmark results:

| Implementation             | ns/op | B/op | allocs/op |
| -------------------------- | ----: | ---: | --------: |
| RingBuffer (overwrite)     | 10.14 |    0 |         0 |
| RingBuffer (non-overwrite) | 10.88 |    0 |         0 |

These results demonstrate allocation-free insertion after initialization.

#### Read Performance

Each operation drains 1,024 integers. Results below use the median of five benchmark runs.

| Implementation   |  ns/op |  B/op | allocs/op |
| ---------------- | -----: | ----: | --------: |
| RingBuffer       |  7,108 | 8,192 |         1 |
| Buffered channel | 17,066 |     0 |         0 |
| Slice queue      |  1,089 |     0 |         0 |

**Observations**

- The slice queue was fastest for the measured drain operation.
- The RingBuffer was approximately 2.4× faster than the buffered channel.
- The RingBuffer allocated one output slice per batch read.
- The buffered channel and slice queue had no measured allocations during their timed drain operations.

**Benchmark methodology:** Queue population was excluded from the timed section. The RingBuffer's `Read()` returns a newly allocated slice, while the channel receives and discards values individually, and the slice queue advances its starting index. Therefore, these results compare the cost of the respective drain operations, not identical API behavior or complete queue lifecycles.

The slice queue's backing-array allocation during repopulation is also excluded from its timed section.

## Design Considerations

The benchmark results highlight an important trade-off:

- A slice queue can achieve very cheap dequeue operations by advancing its slice header.
- A buffered channel provides built-in synchronization and communication between goroutines.
- A ring buffer provides bounded storage and predictable memory reuse.

The RingBuffer is designed for workloads where fixed capacity, continuous reuse of storage, and predictable write behavior matter.

## Project Status

| Component                       | Status          |
| ------------------------------- | --------------- |
| Generic RingBuffer              | Complete        |
| Fixed-size storage              | Complete        |
| Overwrite mode                  | Complete        |
| Non-overwrite mode              | Complete        |
| Runtime overwrite configuration | Complete        |
| Unit tests                      | In progress     |
| Write benchmarks                | Implemented     |
| Read benchmarks                 | Implemented     |
| Buffered channel comparison     | Implemented     |
| Slice queue comparison          | Implemented     |
| Unsafe-based implementation     | Planned         |
| Concurrent implementation       | Not implemented |

## Future Improvements

- Implement an unsafe-based alternative and benchmark it against the slice-based implementation.
- Benchmark complete queue lifecycles, including population and draining.
- Investigate allocation-free read APIs.
- Add concurrent benchmarks if a thread-safe implementation is introduced.
- Compare performance across different buffer capacities and element types.
- Use `benchstat` to analyze repeated benchmark results.

## Notes

This implementation is not currently thread-safe. Concurrent access requires external synchronization.

Benchmark results are hardware-, Go-version-, and workload-dependent. They should be treated as observations from the tested environment rather than universal performance guarantees.

## License

MIT
