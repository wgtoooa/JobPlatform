package postgres

import "worker/internal/domain"
import "time"

func (w Worker) Register(worker *Worker) error {
	//TODO implement me
	panic("implement me")
}

func (w Worker) GetByID(ID string) (*Worker, error) {
	//TODO implement me
	panic("implement me")
}

func (w Worker) Update(worker *Worker) error {
	//TODO implement me
	panic("implement me")
}

func (w Worker) UpdateHeartbeat(workerID string, heartbeat time.Time) error {
	//TODO implement me
	panic("implement me")
}

func (w Worker) GetActive(since time.Time) ([]*Worker, error) {
	//TODO implement me
	panic("implement me")
}
