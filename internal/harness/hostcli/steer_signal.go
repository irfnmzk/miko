package hostcli

import "sync"

type SteerSignal struct {
	mutex   sync.Mutex
	waiting []chan struct{}
}

func (signal *SteerSignal) Next() <-chan struct{} {
	signal.mutex.Lock()
	defer signal.mutex.Unlock()
	waiting := make(chan struct{})
	signal.waiting = append(signal.waiting, waiting)
	return waiting
}

func (signal *SteerSignal) Fire() {
	signal.mutex.Lock()
	defer signal.mutex.Unlock()
	for _, waiting := range signal.waiting {
		close(waiting)
	}
	signal.waiting = nil
}

func (signal *SteerSignal) Reset() {
	signal.mutex.Lock()
	defer signal.mutex.Unlock()
	signal.waiting = nil
}
