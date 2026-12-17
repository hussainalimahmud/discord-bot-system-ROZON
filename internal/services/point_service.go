package services

import (
	"rozon-go-bot/internal/models"
	"rozon-go-bot/internal/repositories"
)

type PointService struct {
	repo *repositories.UserRepository
}

func NewPointService(repo *repositories.UserRepository) *PointService {
	return &PointService{repo: repo}
}

func (s *PointService) EnsureUser(userID string) error {
	return s.repo.EnsureUser(userID)
}

func (s *PointService) GetStats(userID string) (int64, int64, error) {
	return s.repo.GetStats(userID)
}

func (s *PointService) RecordMessage(userID string, toxic bool) (int64, int64, error) {
	return s.repo.RecordMessage(userID, toxic)
}

func (s *PointService) AddPoints(userID string, amount int64) (int64, error) {
	return s.repo.AddPoints(userID, amount)
}

func (s *PointService) GetAllPoints() map[string]int64 {
	return s.repo.GetAllPoints()
}

func (s *PointService) ListLeaderboard() ([]models.User, error) {
	return s.repo.ListLeaderboard()
}
