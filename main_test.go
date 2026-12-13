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

func TestSetOverWrite(t *testing.T) {
	rb := New[int](3, false)

	for i := 1; i <= 3; i++ {
		inserted := rb.Insert(i)
		if !inserted {
			t.Fatalf("Insert (%d) unexpectedly failed", i)
		}

	}

	input := 4
	rb.SetOverWrite(true)
	inserted := rb.Insert(input)
	if !inserted || rb.Len() != 3 {
		t.Fatalf("Insert (%d) unexpectedly failed", input)
	}

	got := rb.Read()
	want := []int{2, 3, 4}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("third Read() = %v, want %v", got, want)
	}
}

func TestNonOverwriteMode(t *testing.T) {
	rb := New[int](3, false)

	// Insert enough items to wrap around.
	for i := 1; i <= 6; i++ {
		inserted := rb.Insert(i)
		if i <= 3 {
			if !inserted {
				t.Fatalf("Insert (%d) was %v, expecting true", i, inserted)
			}
		} else {
			if inserted || rb.Len() != 3 {
				t.Fatalf("Insert (%d) was %v, expecting false", i, inserted)
			}

			if !rb.Full() {
				t.Fatalf("Buffer should remain full after rejected insertion")
			}
		}
	}

	got := rb.Read()
	want := []int{1, 2, 3}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("first Read() = %v, want %v", got, want)
	}
}

func TestNewZeroCapacityPanic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for zero capacity")
		} else if r != "ring buffer size must be greater than zero" {
			t.Fatalf("unexpected panic value: %v", r)
		}
	}()

	New[int](0, true)
}

func TestEmptyBuffer(t *testing.T) {
	rb := New[int](5, true)

	if got := rb.Len(); got != 0 {
		t.Fatalf("Len() = %d, want 0", got)
	}

	if !rb.Empty() {
		t.Fatalf("Len() = false, want true")
	}

	if rb.Full() {
		t.Fatal("Full() = true, want false")
	}

	if got := rb.Cap(); got != 5 {
		t.Fatalf("Cap() = %d, want 5", got)
	}

	out := rb.Read()
	if len(out) != 0 {
		t.Fatalf("Read() on empty returned %v, want empty", out)
	}

	if !rb.Empty() {
		t.Fatal("buffer not empty after Read() on empty buffer")
	}

	// Empty Read must not disturb curors: next insert must be readable.
	rb.Insert(42)
	got := rb.Read()
	if len(got) != 1 || got[0] != 42 {
		t.Fatalf("after empty Read, Insert(42)+Read() = %v, want [42]", got)
	}
}
