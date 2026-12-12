package main

import "fmt"

type RingBuffer[T any] struct {
	data       []T
	size       int
	nextRead   int
	lastInsert int
	count      int
}

func New[T any](size int) *RingBuffer[T] {
	return &RingBuffer[T]{
		data:       make([]T, size),
		size:       size,
		lastInsert: -1,
		count:      0,
	}
}

func (r *RingBuffer[T]) Insert(input T) {
	if r.size <= 0 {
		return
	}

	r.lastInsert = (r.lastInsert + 1) % r.size
	r.data[r.lastInsert] = input

	if r.count < r.size {
		r.count++
	} else {
		r.nextRead = (r.nextRead + 1) % r.size
	}
}

func (r *RingBuffer[T]) Read() []T {
	output := make([]T, 0, r.count)
	for i := 0; i < r.count; i++ {
		output = append(output, r.data[r.nextRead])
		r.nextRead = (r.nextRead + 1) % r.size
	}
	r.count = 0
	r.lastInsert = -1
	return output
}

func main() {
	rb := New[int](5)
	fmt.Println("Empty test")

	fmt.Println(rb.Read())

	currentRune := 'a' - 1
	for i := 0; i < 10; i++ {
		currentRune++
		rb.Insert(int(currentRune))
	}

	fmt.Println("Full test:")
	var word []string
	for _, v := range rb.Read() {
		word = append(word, string(v))
	}

	fmt.Println(word)
}
