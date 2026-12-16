package auth

import "time"

const (
	failureWindow = time.Minute
	maxFailures   = 10
)

func (service *Service) tooManyFailures() bool {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.dropOldFailures()
	return len(service.failures) >= maxFailures
}

func (service *Service) noteFailure() {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.failures = append(service.failures, service.options.Now())
}

func (service *Service) dropOldFailures() {
	cutoff := service.options.Now().Add(-failureWindow)
	kept := service.failures[:0]
	for _, failure := range service.failures {
		if failure.After(cutoff) {
			kept = append(kept, failure)
		}
	}
	service.failures = kept
}
