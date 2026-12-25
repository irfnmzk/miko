package cloud

import (
	"sync"
	"time"
)

const (
	maxUnacknowledged = 256
	resendAfter       = 2 * time.Second
	giveUpAfter       = 30 * time.Second
)

type sentFrame struct {
	encoded     []byte
	sentAt      time.Time
	firstSentAt time.Time
}

type outbox struct {
	mutex    sync.Mutex
	room     *sync.Cond
	sequence int64
	waiting  map[int64]sentFrame
	closed   bool
}

func newOutbox() *outbox {
	box := &outbox{waiting: map[int64]sentFrame{}}
	box.room = sync.NewCond(&box.mutex)
	return box
}

func (box *outbox) add(payloadType uint32, payload []byte, now time.Time) ([]byte, bool) {
	box.mutex.Lock()
	defer box.mutex.Unlock()
	for len(box.waiting) >= maxUnacknowledged && !box.closed {
		box.room.Wait()
	}
	if box.closed {
		return nil, false
	}
	flags := uint64(frameFlagsData)
	if box.sequence == 0 {
		flags = frameFlagsFirst
	}
	message := frame{kind: frameTypeInput, sequence: box.sequence, flags: flags, id: newFrameID(), payloadType: payloadType, payload: payload}
	encoded := message.encode(now)
	box.waiting[box.sequence] = sentFrame{encoded: encoded, sentAt: now, firstSentAt: now}
	box.sequence++
	return encoded, true
}

func (box *outbox) acknowledge(sequence int64) {
	box.mutex.Lock()
	defer box.mutex.Unlock()
	delete(box.waiting, sequence)
	box.room.Broadcast()
}

func (box *outbox) overdue(now time.Time) [][]byte {
	box.mutex.Lock()
	defer box.mutex.Unlock()
	overdue := [][]byte{}
	for sequence, sent := range box.waiting {
		if now.Sub(sent.sentAt) < resendAfter {
			continue
		}
		box.waiting[sequence] = sentFrame{encoded: sent.encoded, sentAt: now, firstSentAt: sent.firstSentAt}
		overdue = append(overdue, sent.encoded)
	}
	return overdue
}

func (box *outbox) isAbandoned(now time.Time) bool {
	box.mutex.Lock()
	defer box.mutex.Unlock()
	for _, sent := range box.waiting {
		if now.Sub(sent.firstSentAt) >= giveUpAfter {
			return true
		}
	}
	return false
}

func (box *outbox) close() {
	box.mutex.Lock()
	defer box.mutex.Unlock()
	box.closed = true
	box.room.Broadcast()
}
