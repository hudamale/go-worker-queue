package worker

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type Job struct {
	Payload string
	Retries int
}

func StartWorkerPool(ctx context.Context, numWorkers int, jobs <-chan Job, retry chan<- Job) {

	for i := 1; i <= numWorkers; i++ {

		go func(id int) {

			for {

				select {

				case <-ctx.Done():
					fmt.Printf("Worker %d shutting down\n", id)
					return

				case job := <-jobs:

					fmt.Printf("Worker %d processing: %s\n", id, job.Payload)

					err := process(job.Payload)

					if err != nil {

						fmt.Printf("Worker %d failed: %s\n", id, job.Payload)

						// el worker solo envía a retry
						retry <- job
						continue
					}

					fmt.Printf("Worker %d completed: %s\n", id, job.Payload)

				}

			}

		}(i)

	}
}

func process(payload string) error {

	time.Sleep(2 * time.Second)

	if payload == "fail" {
		return errors.New("error simulado")
	}

	return nil
}
