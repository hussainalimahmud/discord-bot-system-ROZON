package services

import "sync"

type GuardOwner struct {
	IsAdminBesar bool
	ChannelID    string
}

type GuardService struct {
	mu      sync.Mutex
	owners  map[string]GuardOwner
	pending map[string]pendingVoiceJoin
}

type pendingVoiceJoin struct {
	channelID string
	result    chan bool
}

func NewGuardService() *GuardService {
	return &GuardService{
		owners:  make(map[string]GuardOwner),
		pending: make(map[string]pendingVoiceJoin),
	}
}

func (s *GuardService) BeginJoin(guildID, channelID string) (<-chan bool, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.pending[guildID]; exists {
		return nil, false
	}
	result := make(chan bool, 1)
	s.pending[guildID] = pendingVoiceJoin{channelID: channelID, result: result}
	return result, true
}

func (s *GuardService) ConfirmJoin(guildID, channelID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pending, exists := s.pending[guildID]
	if !exists {
		return
	}
	delete(s.pending, guildID)
	pending.result <- channelID == pending.channelID
}

func (s *GuardService) CancelJoin(guildID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.pending, guildID)
}

// Reset clears temporary voice-guard ownership when the bot starts a new
// Discord session. This state is intentionally not persisted across restarts.
func (s *GuardService) Reset() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	count := len(s.owners)
	s.owners = make(map[string]GuardOwner)
	for guildID, pending := range s.pending {
		delete(s.pending, guildID)
		pending.result <- false
	}
	return count
}

func (s *GuardService) SetOwner(guildID string, owner GuardOwner) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.owners[guildID] = owner
}

func (s *GuardService) Owner(guildID string) (GuardOwner, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner, ok := s.owners[guildID]
	return owner, ok
}

func (s *GuardService) Remove(guildID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.owners[guildID]; !ok {
		return false
	}
	delete(s.owners, guildID)
	return true
}

func (s *GuardService) GuildIDs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := make([]string, 0, len(s.owners))
	for guildID := range s.owners {
		ids = append(ids, guildID)
	}
	return ids
}
