package main

import "fmt"

type RingBuffer[T any] struct {
	data      []T
	size      int
	count     int
	overwrite bool
	nextRead  int
	nextWrite int
}

func New[T any](size int, overwrite bool) *RingBuffer[T] {
	if size <= 0 {
		panic("ring buffer size must be greater than zero")
	}

	return &RingBuffer[T]{
		overwrite: overwrite,
		size:      size,
		data:      make([]T, size),
	}
}

func (r *RingBuffer[T]) Len() int {
	return r.count
}

func (r *RingBuffer[T]) Cap() int {
	return r.size
}

func (r *RingBuffer[T]) Full() bool {
	return r.count == r.size
}

func (r *RingBuffer[T]) Empty() bool {
	return r.count == 0
}

func (r *RingBuffer[T]) SetOverWrite(overwrite bool) {
	r.overwrite = overwrite
}

func (r *RingBuffer[T]) Insert(input T) bool {
	if r.count == r.size {
		if !r.overwrite {
			return false
		}

		// Discard the oldest item.
		r.nextRead = (r.nextRead + 1) % r.size
	} else {
		r.count++
	}

	// Write to next available position
	r.data[r.nextWrite] = input

	// Advance the write position
	r.nextWrite = (r.nextWrite + 1) % r.size

	return true
}

func (r *RingBuffer[T]) Read() []T {
	output := make([]T, 0, r.count)

	for i := 0; i < r.count; i++ {
		output = append(output, r.data[r.nextRead])
		r.nextRead = (r.nextRead + 1) % r.size
	}

	r.count = 0
	r.nextRead = r.nextWrite

	return output
}

func main() {
	rb := New[int](5, true)

	for i := 1; i <= 10; i++ {
		inserted := rb.Insert(i)
		fmt.Println("inserted: ", i, inserted)
	}

	fmt.Println("Read: ", rb.Read())
}
