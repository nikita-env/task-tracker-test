package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	// 1. Рассчитываем список дат на основе настроек периодичности
	targetDates := s.calculateDates(normalized)

	var firstCreated *taskdomain.Task
	now := s.now()

	// 2. Создаем задачи в цикле для каждой рассчитанной даты
	for i, scheduledDate := range targetDates {
		model := &taskdomain.Task{
			Title:          normalized.Title,
			Description:    normalized.Description,
			Status:         normalized.Status,
			RecurrenceType: normalized.RecurrenceType,
			Interval:       normalized.Interval,
			DayOfMonth:     normalized.DayOfMonth,
			SpecificDates:  normalized.SpecificDates,
			Parity:         normalized.Parity,
			ScheduledFor:   scheduledDate,
			CreatedAt:      now,
			UpdatedAt:      now,
		}

		created, err := s.repo.Create(ctx, model)
		if err != nil {
			return nil, fmt.Errorf("failed to create task for date %v: %w", scheduledDate, err)
		}

		// Запоминаем первую созданную задачу, чтобы вернуть её в ответе API
		if i == 0 {
			firstCreated = created
		}
	}

	return firstCreated, nil
}

// calculateDates — это "мозг" твоего приложения. Здесь живет логика планирования.
func (s *Service) calculateDates(input CreateInput) []time.Time {
	var dates []time.Time
	start := input.ScheduledFor
	if start.IsZero() {
		start = s.now()
	}

	// Установим горизонт планирования — 30 дней вперед от даты старта
	horizon := start.AddDate(0, 0, 30)

	switch input.RecurrenceType {
	case "daily":
		// Ежедневные задачи (каждый n-й день)
		interval := 1
		if input.Interval != nil && *input.Interval > 0 {
			interval = *input.Interval
		}
		for d := start; d.Before(horizon) || d.Equal(start); d = d.AddDate(0, 0, interval) {
			dates = append(dates, d)
			if len(dates) >= 50 {
				break
			} // Ограничитель, чтобы не уйти в бесконечный цикл
		}

	case "monthly":
		// Ежемесячные задачи (на определенное число месяца)
		if input.DayOfMonth != nil {
			day := *input.DayOfMonth
			// Генерируем на текущий и следующий месяц
			for i := 0; i < 2; i++ {
				// Создаем дату для i-го месяца от текущего
				d := time.Date(start.Year(), start.Month()+time.Month(i), day, start.Hour(), start.Minute(), 0, 0, start.Location())
				if d.After(start) || d.Equal(start) {
					dates = append(dates, d)
				}
			}
		}

	case "parity":
		// Четные/нечетные дни месяца
		for d := start; d.Before(horizon); d = d.AddDate(0, 0, 1) {
			isEven := d.Day()%2 == 0
			if (input.Parity == "even" && isEven) || (input.Parity == "odd" && !isEven) {
				dates = append(dates, d)
			}
		}

	case "dates":
		// Задачи на конкретный список дат
		for _, dateStr := range input.SpecificDates {
			t, err := time.Parse(time.RFC3339, dateStr)
			if err == nil {
				dates = append(dates, t)
			}
		}

	default:
		// Обычная разовая задача
		dates = append(dates, start)
	}

	return dates
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:             id,
		Title:          normalized.Title,
		Description:    normalized.Description,
		Status:         normalized.Status,
		RecurrenceType: normalized.RecurrenceType,
		Interval:       normalized.Interval,
		DayOfMonth:     normalized.DayOfMonth,
		SpecificDates:  normalized.SpecificDates,
		Parity:         normalized.Parity,
		ScheduledFor:   normalized.ScheduledFor,
		UpdatedAt:      s.now(),
	}

	return s.repo.Update(ctx, model)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}
	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	return input, nil
}
