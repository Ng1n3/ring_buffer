package main

import "testing"

const benchN = 1024

func BenchmarkInsert(b *testing.B) {
	rb := New[int](benchN, true)
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		rb.Insert(i)
	}
}

func BenchmarkNonOverwrite(b *testing.B) {
	rb := New[int](benchN, false)
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if !rb.Insert(i) {
			b.Fatal("unexpected insertion failure")
		}
		if rb.Full() {
			b.StopTimer()
			rb.Read()
			b.StartTimer()
		}
	}
	b.StopTimer()
}

func BenchmarkReadDrain(b *testing.B) {
	b.Run("RingBuffer", func(b *testing.B) {
		rb := New[int](benchN, true)
		b.ReportAllocs()

		for i := 0; i < b.N; i++ {
			b.StopTimer()
			for j := 0; j < benchN; j++ {
				rb.Insert(j)
			}
			b.StartTimer()

			rb.Read()
			b.StopTimer()
		}
	})
	b.ResetTimer()

	b.Run("BufferedChannel", func(b *testing.B) {
		b.ReportAllocs()
		ch := make(chan int, benchN)

		for i := 0; i < b.N; i++ {
			b.StopTimer()
			for j := 0; j < benchN; j++ {
				ch <- j
			}
			b.StartTimer()

			for j := 0; j < benchN; j++ {
				<-ch
			}

			b.StopTimer()
		}
	})

	b.Run("SliceQueue", func(b *testing.B) {
		b.ReportAllocs()
		ch := make([]int, 0, benchN)

		for i := 0; i < b.N; i++ {
			b.StopTimer()
			for j := 0; j < benchN; j++ {
				ch = append(ch, j)
			}
			b.StartTimer()

			for j := 0; j < benchN; j++ {
				ch = ch[1:]
			}

			b.StopTimer()
		}
	})
}
