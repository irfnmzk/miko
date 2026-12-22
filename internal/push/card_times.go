package push

import "time"

func (times *cardTimes) mark(sessionID string, at time.Time) {
	times.mutex.Lock()
	defer times.mutex.Unlock()
	times.raised[sessionID] = at
}

func (times *cardTimes) takeRaisedSince(sessionID string, since time.Time) bool {
	times.mutex.Lock()
	defer times.mutex.Unlock()
	raised, found := times.raised[sessionID]
	delete(times.raised, sessionID)
	return found && !raised.Before(since)
}
