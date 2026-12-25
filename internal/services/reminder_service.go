package services

import (
	"time"

	"rozon-go-bot/internal/models"
	"rozon-go-bot/internal/repositories"
)

type ReminderService struct {
	repo *repositories.ReminderRepository
}

func NewReminderService(repo *repositories.ReminderRepository) *ReminderService {
	return &ReminderService{repo: repo}
}

func (s *ReminderService) Add(userID, channelID, task string, waktu time.Time, isPublic bool) error {
	return s.repo.Insert(userID, channelID, task, waktu, isPublic)
}

func (s *ReminderService) ListAll() ([]models.Reminder, error) {
	return s.repo.ListAll()
}

func (s *ReminderService) ListDue(now time.Time) ([]models.Reminder, error) {
	return s.repo.ListDue(now)
}

func (s *ReminderService) DeleteByID(id int) error {
	return s.repo.DeleteByID(id)
}

func (s *ReminderService) UpdateByID(id int, task string, waktu time.Time, isPublic bool) error {
	return s.repo.UpdateByID(id, task, waktu, isPublic)
}

func (s *ReminderService) DeleteByIDs(ids []string) error {
	return s.repo.DeleteByIDs(ids)
}
