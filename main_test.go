package main

import (
	"reflect"
	"testing"
)

func TestRingBufferWrapDrainAndReuse(t *testing.T) {
	rb := New[int](5, true)

	// Insert enough items to wrap around.
	for i := 1; i <= 8; i++ {
		if !rb.Insert(i) {
			t.Fatalf("Insert(%d) unexpectedly failed", i)
		}
	}

	// The oldest three items should have been overwritten
	got := rb.Read()
	want := []int{4, 5, 6, 7, 8}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("first Read() = %v, want %v", got, want)
	}

	// Insert again after draining.
	for i := 9; i <= 12; i++ {
		if !rb.Insert(i) {
			t.Fatalf("Insert(%d) unexpectedly failed", i)
		}
	}

	// Verify that the buffer can be reused correctly.
	got = rb.Read()
	want = []int{9, 10, 11, 12}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("second read() = %v, want %v", got, want)
	}

	// verify that draining leaves the buffer empty.
	got = rb.Read()
	want = []int{}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("third Read() = %v, want %v", got, want)
	}
}
