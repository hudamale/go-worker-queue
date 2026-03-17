package port

import "go-worker-queue/domain"

// JobRepository es un puerto secundario (adapters-out) para persistir y recuperar jobs.
type JobRepository interface {
	Enqueue(job domain.Job) error
	Dequeue(processingQueue string) (domain.Job, error)
	Ack(processingQueue string, job domain.Job) error
	DeadLetter(job domain.Job) error
}
