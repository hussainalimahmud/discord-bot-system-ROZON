package services

import (
	"strings"
	"sync"
	"time"

	"rozon-go-bot/internal/repositories"
)

const (
	TicketCleanupInterval   = 5 * time.Minute
	TicketInactivityTimeout = 1 * time.Hour
)

type TicketService struct {
	mu       sync.Mutex
	activity map[string]time.Time
	repo     *repositories.TicketRepository
}

func NewTicketService(repo *repositories.TicketRepository) (*TicketService, error) {
	service := &TicketService{
		activity: make(map[string]time.Time),
		repo:     repo,
	}
	items, err := repo.ListAll()
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		service.activity[item.ChannelID] = item.LastActivity
	}
	return service, nil
}

func (s *TicketService) Track(channelID string, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.repo.Upsert(channelID, now); err != nil {
		return err
	}
	s.activity[channelID] = now
	return nil
}

func (s *TicketService) TouchIfTracked(channelID string, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.activity[channelID]; ok {
		updated, err := s.repo.Touch(channelID, now)
		if err != nil {
			return err
		}
		if !updated {
			return nil
		}
		s.activity[channelID] = now
	}
	return nil
}

func (s *TicketService) Remove(channelID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.repo.Delete(channelID); err != nil {
		return err
	}
	delete(s.activity, channelID)
	return nil
}

func (s *TicketService) ChannelIDs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := make([]string, 0, len(s.activity))
	for chID := range s.activity {
		ids = append(ids, chID)
	}
	return ids
}

func (s *TicketService) IsTracked(channelID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.activity[channelID]
	return ok
}

func (s *TicketService) Expired(now time.Time) []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	var expired []string
	for chID, last := range s.activity {
		if now.Sub(last) >= TicketInactivityTimeout {
			expired = append(expired, chID)
		}
	}
	return expired
}

func SanitizeChannelName(text string) string {
	text = strings.ToLower(strings.TrimSpace(text))
	replacer := strings.NewReplacer(" ", "-", "_", "-", ".", "-", ",", "-", "--", "-")
	text = replacer.Replace(text)

	var builder strings.Builder
	lastDash := false
	for _, r := range text {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			builder.WriteRune(r)
			lastDash = false
			continue
		}
		if r == '-' && !lastDash {
			builder.WriteRune('-')
			lastDash = true
		}
	}
	result := strings.Trim(builder.String(), "-")
	if result == "" {
		return "member"
	}
	return result
}
