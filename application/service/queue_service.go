package service

import (
	"context"
	"fmt"

	"go-worker-queue/application/port"
	"go-worker-queue/domain"
)

// QueueService orquesta el flujo de trabajo de encolado y procesamiento.
type QueueService struct {
	repo       port.JobRepository
	processor  port.JobProcessor
	maxRetries int
}

func NewQueueService(repo port.JobRepository, processor port.JobProcessor, maxRetries int) *QueueService {
	return &QueueService{
		repo:       repo,
		processor:  processor,
		maxRetries: maxRetries,
	}
}

func (s *QueueService) Enqueue(ctx context.Context, payload string) (domain.Job, error) {
	if payload == "" {
		return domain.Job{}, fmt.Errorf("%w: payload empty", domain.ErrJobInvalid)
	}
	job := domain.NewJob("", payload)
	if err := s.repo.Enqueue(job); err != nil {
		return domain.Job{}, fmt.Errorf("enqueue failed: %w", err)
	}
	return job, nil
}

func (s *QueueService) ProcessNext(ctx context.Context, processingQueue string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}

	job, err := s.repo.Dequeue(processingQueue)
	if err != nil {
		return fmt.Errorf("dequeue failed: %w", err)
	}

	if err := s.processor.Process(job); err != nil {
		job.IncrementRetries()
		ackErr := s.repo.Ack(processingQueue, job)
		if ackErr != nil {
			return fmt.Errorf("ack failed after process error: %w", ackErr)
		}

		if job.IsDead(s.maxRetries) {
			if dlqErr := s.repo.DeadLetter(job); dlqErr != nil {
				return fmt.Errorf("dead-letter failed: %w", dlqErr)
			}
			return fmt.Errorf("job dead-lettered after retries: %w", err)
		}

		if enqueueErr := s.repo.Enqueue(job); enqueueErr != nil {
			return fmt.Errorf("retry enqueue failed: %w", enqueueErr)
		}
		return fmt.Errorf("job processing failed: %w", err)
	}

	if err := s.repo.Ack(processingQueue, job); err != nil {
		return fmt.Errorf("ack failed after success: %w", err)
	}

	return nil
}
