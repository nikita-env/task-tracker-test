package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

// Эта структура используется для создания и редактирования (POST/PUT)
type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`

	RecurrenceType taskdomain.RecurrenceType `json:"recurrence_type"`
	Interval       *int                      `json:"interval,omitempty"`
	DayOfMonth     *int                      `json:"day_of_month,omitempty"`
	SpecificDates  []string                  `json:"specific_dates,omitempty"`
	Parity         string                    `json:"parity,omitempty"`

	// ДОБАВЬ ВОТ ЭТУ СТРОЧКУ:
	ScheduledFor time.Time `json:"scheduled_for"`
}

// Эта структура используется для отправки данных пользователю (GET)
type taskDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`

	// Поля периодичности в ответе API
	RecurrenceType taskdomain.RecurrenceType `json:"recurrence_type"`
	ScheduledFor   time.Time                 `json:"scheduled_for"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Маппер: превращает доменную модель (из БД) в DTO (для JSON ответа)
func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:             task.ID,
		Title:          task.Title,
		Description:    task.Description,
		Status:         task.Status,
		RecurrenceType: task.RecurrenceType,
		ScheduledFor:   task.ScheduledFor,
		CreatedAt:      task.CreatedAt,
		UpdatedAt:      task.UpdatedAt,
	}
}
