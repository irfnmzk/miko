package computer

import "sync"

type tailBuffer struct {
	mutex sync.Mutex
	limit int
	data  []byte
}

func newTailBuffer(limit int) *tailBuffer {
	return &tailBuffer{limit: limit}
}

func (buffer *tailBuffer) Write(chunk []byte) (int, error) {
	buffer.mutex.Lock()
	defer buffer.mutex.Unlock()
	buffer.data = append(buffer.data, chunk...)
	if overflow := len(buffer.data) - buffer.limit; overflow > 0 {
		buffer.data = append([]byte(nil), buffer.data[overflow:]...)
	}
	return len(chunk), nil
}

func (buffer *tailBuffer) Bytes() []byte {
	buffer.mutex.Lock()
	defer buffer.mutex.Unlock()
	return append([]byte(nil), buffer.data...)
}
