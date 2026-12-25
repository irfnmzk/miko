package home

type Progress func(copied int64, total int64)

type copyCounter struct {
	copied int64
	total  int64
	report Progress
}

func newCopyCounter(total int64, report Progress) *copyCounter {
	return &copyCounter{total: total, report: report}
}

func (counter *copyCounter) Write(content []byte) (int, error) {
	counter.copied += int64(len(content))
	counter.report(counter.copied, counter.total)
	return len(content), nil
}
