package domain

import "time"

type WorkerRepository interface {
	Register(worker *Worker) error
	GetByID(ID string) (*Worker, error)
	Update(worker *Worker) error
	UpdateHeartbeat(workerID string, heartbeat time.Time) error
	GetActive(since time.Time) ([]*Worker, error)
}
