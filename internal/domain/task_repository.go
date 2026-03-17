package domain

type TaskRepository interface {
	Create(task *Task) error
	GetByID(ID string) (*Task, error)
	Update(task *Task) error
	GetPending(limit int) ([]*Task, error)
}
