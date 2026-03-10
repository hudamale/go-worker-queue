package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-worker-queue/internal/queue"
	"go-worker-queue/internal/worker"
	"go-worker-queue/pkg/redis"
)

func main() {

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	rdb := redis.Connect()
	q := queue.RedisQueue{Client: rdb}

	jobs := make(chan worker.Job, 100)
	retry := make(chan worker.Job, 100)

	// iniciar workers
	worker.StartWorkerPool(ctx, 10, jobs, retry)

	fmt.Println("Worker pool started")

	// señales del sistema
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	// goroutine para shutdown
	go func() {

		sig := <-sigs
		fmt.Println("Signal received:", sig)

		cancel()

	}()

	// dispatcher
	go func() {

		for {

			select {

			case <-ctx.Done():
				fmt.Println("Dispatcher shutting down")
				return

			default:

				job, err := q.PopProcessing("email_jobs", "processing_jobs")

				if err != nil {
					time.Sleep(time.Second)
					continue
				}

				jobs <- worker.Job{
					Payload: job,
					Retries: 0,
				}

			}
		}

	}()

	// retry handler
	go func() {

		maxRetries := 5

		for {

			select {

			case <-ctx.Done():
				fmt.Println("Retry handler shutting down")
				return

			case job := <-retry:

				if job.Retries >= maxRetries {
					fmt.Println("Job falló definitivamente:", job.Payload)
					continue
				}

				job.Retries++

				delay := time.Second * time.Duration(1<<job.Retries)
				if delay > 30*time.Second {
					delay = 30 * time.Second
				}
				fmt.Printf(
					"Retry #%d para job %s en %v\n",
					job.Retries,
					job.Payload,
					delay,
				)

				time.Sleep(delay)

				jobs <- job
			}

		}

	}()

	// esperar cancelación
	<-ctx.Done()

	fmt.Println("Worker shutting down...")

	time.Sleep(2 * time.Second)
}
