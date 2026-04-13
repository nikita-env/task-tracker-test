package task

import "time"

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

// Добавляем константы для типов периодичности (как просили в ТЗ)
type RecurrenceType string

const (
	RecurrenceNone     RecurrenceType = "none"           // Обычная разовая задача
	RecurrenceDaily    RecurrenceType = "daily"          // Каждый n-й день
	RecurrenceMonthly  RecurrenceType = "monthly"        // Число месяца (1-30)
	RecurrenceSpecific RecurrenceType = "specific_dates" // Конкретные даты
	RecurrenceParity   RecurrenceType = "parity"         // Четные/нечетные
)

type Task struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      Status `json:"status"`

	// --- НОВЫЕ ПОЛЯ ДЛЯ ПЕРИОДИЧНОСТИ ---

	RecurrenceType RecurrenceType `json:"recurrence_type" db:"recurrence_type"`

	// Используем указатель *int. Если задача не "daily", тут будет лежать nil (в базе - null).
	// Это лучше, чем просто int, который по умолчанию равен 0.
	Interval *int `json:"interval,omitempty" db:"interval"`

	// Для ежемесячных задач (1-30)
	DayOfMonth *int `json:"day_of_month,omitempty" db:"day_of_month"`

	// Для конкретных дат. В Go слайс строк часто удобнее для передачи по API, чем time.Time
	SpecificDates []string `json:"specific_dates,omitempty" db:"specific_dates"`

	// 'even' (четные) или 'odd' (нечетные)
	Parity string `json:"parity,omitempty" db:"parity"`

	// Дата, на которую запланирован именно этот экземпляр задачи
	// (ведь если мы создаем серию из 10 задач, у каждой должна быть своя дата выполнения)
	ScheduledFor time.Time `json:"scheduled_for" db:"scheduled_for"`

	// ------------------------------------

	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}
