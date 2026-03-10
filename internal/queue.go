package internal

type Job struct {
	ID int
}

type JobQueue struct {
	ch chan Job
}

func NewJobQueue(size int) *JobQueue {
	return &JobQueue{
		ch: make(chan Job, size),
	}
}

func (q *JobQueue) Enqueue(job Job) bool {
	select {
	case q.ch <- job:
		return true
	default:
		return false // queue full
	}
}

func (q *JobQueue) Channel() <-chan Job {
	return q.ch
}