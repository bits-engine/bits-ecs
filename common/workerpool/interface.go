package workerpool

import "sync"

type Task func()

type job struct {
	t  Task
	wg *sync.WaitGroup
}

type WorkerPool interface {
	WorkerCount() int
	Stop()
	AddTo(workerID int, t Task, wg *sync.WaitGroup)
	Add(t Task, wg *sync.WaitGroup)
}
