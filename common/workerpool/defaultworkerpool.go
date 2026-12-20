package workerpool

import "sync"

type defaultWorkerPool struct {
	jobs        chan job
	workerCount int
}

func spawnWorker(jobsChan <-chan job) {
	go func() {
		for j := range jobsChan {
			j.t()

			if j.wg != nil {
				j.wg.Done()
			}
		}
	}()
}

func NewDefaultWorkerPool(workersCount int) *defaultWorkerPool {
	// multiplied by two to be able to get many tasks
	jobsChan := make(chan job, workersCount*2)

	for range workersCount {
		spawnWorker(jobsChan)
	}

	return &defaultWorkerPool{
		jobs:        jobsChan,
		workerCount: workersCount,
	}
}

// Add implements [WorkerPool].
func (d *defaultWorkerPool) Add(t Task, wg *sync.WaitGroup) {
	newJob := job{
		t:  t,
		wg: wg,
	}

	if (wg != nil) {
		wg.Add(1)
	}
	d.jobs <- newJob
}

// AddTo implements [WorkerPool].
func (d *defaultWorkerPool) AddTo(workerID int, t Task, wg *sync.WaitGroup) {
	d.Add(t, wg)
}

// Stop implements [WorkerPool].
func (d *defaultWorkerPool) Stop() {
	close(d.jobs)
}

// WorkerCount implements [WorkerPool].
func (d *defaultWorkerPool) WorkerCount() int {
	return d.workerCount
}

var _ WorkerPool = &defaultWorkerPool{}
