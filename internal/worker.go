package internal

import (
	"fmt"
	"time"
)

func StartWorkerPool(numWorkers int, jobs <-chan Job, metrics *Metrics) {
	for w := 1; w <= numWorkers; w++ {
		go worker(w, jobs, metrics)
	}
}

func worker(id int, jobs <-chan Job, metrics *Metrics) {
	for job := range jobs {
		fmt.Printf("Worker %d processing job %d\n", id, job.ID)
		time.Sleep(500 * time.Millisecond) // simulate work
		metrics.IncProcessed()
	}
}