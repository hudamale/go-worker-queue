package port

import "go-worker-queue/domain"

// JobProcessor es un puerto primario para ejecutar la lógica de negocio de un job.
type JobProcessor interface {
	Process(job domain.Job) error
}
