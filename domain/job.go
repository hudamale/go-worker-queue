package domain

import "time"

// Job defines a unit of work in the queue.
type Job struct {
	ID        string    `json:"id"`
	Payload   string    `json:"payload"`
	Retries   int       `json:"retries"`
	CreatedAt time.Time `json:"created_at"`
}

func NewJob(id, payload string) Job {
	return Job{
		ID:        id,
		Payload:   payload,
		Retries:   0,
		CreatedAt: time.Now().UTC(),
	}
}

func (j *Job) IncrementRetries() {
	j.Retries++
}

func (j Job) IsDead(maxRetries int) bool {
	return j.Retries >= maxRetries
}
