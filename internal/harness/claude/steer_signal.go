package claude

import "sync"

type steerSignal struct {
	mutex   sync.Mutex
	waiting []chan struct{}
}

func (signal *steerSignal) next() <-chan struct{} {
	signal.mutex.Lock()
	defer signal.mutex.Unlock()
	waiting := make(chan struct{})
	signal.waiting = append(signal.waiting, waiting)
	return waiting
}

func (signal *steerSignal) fire() {
	signal.mutex.Lock()
	defer signal.mutex.Unlock()
	for _, waiting := range signal.waiting {
		close(waiting)
	}
	signal.waiting = nil
}

func (signal *steerSignal) reset() {
	signal.mutex.Lock()
	defer signal.mutex.Unlock()
	signal.waiting = nil
}
