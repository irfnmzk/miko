package cloud

import "sync"

const maxFramesAhead = 10000

type inbox struct {
	mutex    sync.Mutex
	arrived  *sync.Cond
	expected int64
	early    map[int64]frame
	ordered  []frame
	closed   bool
}

func newInbox() *inbox {
	box := &inbox{early: map[int64]frame{}}
	box.arrived = sync.NewCond(&box.mutex)
	return box
}

func (box *inbox) accept(message frame) bool {
	box.mutex.Lock()
	defer box.mutex.Unlock()
	if message.sequence < box.expected {
		return true
	}
	if message.sequence > box.expected+maxFramesAhead {
		return false
	}
	box.early[message.sequence] = message
	for {
		next, found := box.early[box.expected]
		if !found {
			return true
		}
		delete(box.early, box.expected)
		box.expected++
		box.ordered = append(box.ordered, next)
		box.arrived.Signal()
	}
}

func (box *inbox) next() (frame, bool) {
	box.mutex.Lock()
	defer box.mutex.Unlock()
	for len(box.ordered) == 0 && !box.closed {
		box.arrived.Wait()
	}
	if len(box.ordered) == 0 {
		return frame{}, false
	}
	message := box.ordered[0]
	box.ordered = box.ordered[1:]
	return message, true
}

func (box *inbox) close() {
	box.mutex.Lock()
	defer box.mutex.Unlock()
	box.closed = true
	box.arrived.Broadcast()
}
