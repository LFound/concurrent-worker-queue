package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"time"
	"workerqueue/internal"
)

type ExperimentResult struct {
	SubmissionDelay time.Duration
	Accepted        int
	Rejected        int
	Processed       int
}

func runExperiment(submissionDelay time.Duration) ExperimentResult {
	queue := internal.NewJobQueue(5)
	metrics := &internal.Metrics{}

	internal.StartWorkerPool(3, queue.Channel(), metrics)

	for i := 1; i <= 20; i++ {
		job := internal.Job{ID: i}
		ok := queue.Enqueue(job)

		if ok {
			metrics.IncAccepted()
		} else {
			metrics.IncRejected()
		}

		time.Sleep(submissionDelay)
	}

	time.Sleep(4 * time.Second)

	accepted, rejected, processed := metrics.Snapshot()

	return ExperimentResult{
		SubmissionDelay: submissionDelay,
		Accepted:        accepted,
		Rejected:        rejected,
		Processed:       processed,
	}
}

func saveResults(results []ExperimentResult) error {
	err := os.MkdirAll("results", os.ModePerm)
	if err != nil {
		return err
	}

	file, err := os.Create("results/experiment_results.csv")
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	err = writer.Write([]string{"submission_delay_ms", "accepted", "rejected", "processed"})
	if err != nil {
		return err
	}

	for _, result := range results {
		row := []string{
			strconv.FormatInt(result.SubmissionDelay.Milliseconds(), 10),
			strconv.Itoa(result.Accepted),
			strconv.Itoa(result.Rejected),
			strconv.Itoa(result.Processed),
		}
		err = writer.Write(row)
		if err != nil {
			return err
		}
	}

	return nil
}

func main() {
	fmt.Println("Concurrent Worker Queue Experiment")

	delays := []time.Duration{
		300 * time.Millisecond,
		150 * time.Millisecond,
		50 * time.Millisecond,
	}

	results := make([]ExperimentResult, 0, len(delays))

	for _, delay := range delays {
		fmt.Printf("\n--- Running with submission delay: %v ---\n", delay)
		result := runExperiment(delay)
		results = append(results, result)

		fmt.Printf("Accepted: %d\n", result.Accepted)
		fmt.Printf("Rejected: %d\n", result.Rejected)
		fmt.Printf("Processed: %d\n", result.Processed)
	}

	fmt.Println("\nSummary")
	fmt.Println("Delay | Accepted | Rejected | Processed")
	fmt.Println("----------------------------------------")

	for _, result := range results {
		fmt.Printf(
			"%5v | %8d | %8d | %9d\n",
			result.SubmissionDelay,
			result.Accepted,
			result.Rejected,
			result.Processed,
		)
	}

	err := saveResults(results)
	if err != nil {
		fmt.Println("Error saving results:", err)
		return
	}

	fmt.Println("\nResults saved to results/experiment_results.csv")
}