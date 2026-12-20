
package workerpool

import (
	"fmt"
	"sync"
	"testing"
)

type DummySys struct {
	state      uint64
	iterations int
}

func (s *DummySys) Run() {
	x := s.state

	for range s.iterations {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
	}

	s.state = x
}

func dummyFunc() {}

func BenchmarkDWP(b *testing.B) {
	benchmarkWorkerPool(b, func(n int) WorkerPool {
		return NewDefaultWorkerPool(n)
	})
}

func BenchmarkTBWP(b *testing.B) {
	benchmarkWorkerPool(b, func(n int) WorkerPool {
		return NewThreadBoundWorkerPool(n)
	})
}

func benchmarkWorkerPool(
	b *testing.B,
	factory func(int) WorkerPool,
) {
	const systemCount = 64

	for _, workers := range []int{1, 2, 4, 8} {
		for _, workload := range []string{
			"Empty",
			"Uniform",
			"Uneven",
		} {
			name := fmt.Sprintf(
				"%s/Workers=%d/Systems=%d",
				workload,
				workers,
				systemCount,
			)

			b.Run(name, func(b *testing.B) {
				pool := factory(workers)
				defer pool.Stop()

				tasks := make([]Task, systemCount)
				systems := make([]DummySys, systemCount)

				for i := range systemCount {
					if workload == "Empty" {
						tasks[i] = dummyFunc
						continue
					}

					iterations := 100

					if workload == "Uneven" && i%7 == 0 {
						iterations = 10000
					}

					systems[i] = DummySys{
						state:      uint64(i + 1),
						iterations: iterations,
					}

					tasks[i] = systems[i].Run
				}

				var wg sync.WaitGroup

				b.ReportAllocs()
				b.ResetTimer()

				for range b.N {
					for _, task := range tasks {
						pool.Add(task, &wg)
					}

					wg.Wait()
				}

				b.StopTimer()

				b.ReportMetric(
					float64(b.Elapsed().Nanoseconds()) /
						(float64(b.N) * float64(systemCount)),
					"ns/task",
				)
			})
		}
	}
}

