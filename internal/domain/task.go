package domain

import "time"

type TaskStatus string

const (
	TaskDone    TaskStatus = "done"
	TaskPending            = "pending"
	TaskRunning            = "running"
	TaskFailed             = "failed"
	TaskQueued             = "queued"
)

type Task struct {
	ID         string     `json:"id"`
	Type       string     `json:"type"`
	Payload    string     `json:"payload"`
	Status     TaskStatus `json:"status"`
	Result     []byte     `json:"result"`
	Error      string     `json:"error"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	StartedAt  *time.Time `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
	WorkerID   *string    `json:"worker_id"`
}
