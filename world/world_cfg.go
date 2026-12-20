package world

import "github.com/bits-engine/bits-ecs/common/workerpool"

// Conf configures world.
type Conf struct {
	WorkerPool workerpool.WorkerPool
}
