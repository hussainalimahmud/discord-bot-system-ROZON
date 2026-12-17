package services

import (
	"strings"
	"sync"
	"time"
)

const (
	ChatFloodLimit        = 3
	ChatFloodWindow       = 5 * time.Second
	ChatDuplicateLimit    = 3
	ChatDuplicateWindow   = 8 * time.Second
	ChatStrikeResetAfter  = 5 * time.Minute
	ChatTimeoutResetAfter = 24 * time.Hour
	ChatJailThreshold     = 3

	SoundboardSpamLimit      = 5
	SoundboardTimeWindow     = 10 * time.Second
	VoiceSpamActionLimit     = 6
	VoiceSpamActionWindow    = 15 * time.Second
	VoiceSpamFollowUpWindow  = 10 * time.Second
	VoiceSpamFollowUpActions = 2

	RulesCooldownDuration   = 60 * time.Second
	TriggerCooldownDuration = 30 * time.Second
	PendingDeleteTTL        = 5 * time.Minute
)

type ChatSpamDecision int

const (
	ChatSpamAllowed ChatSpamDecision = iota
	ChatSpamFlood
	ChatSpamDuplicate
)

type chatSpamState struct {
	floodEvents      []time.Time
	duplicateContent string
	duplicateEvents  []time.Time
}

type chatStrikeState struct {
	count   int
	resetAt time.Time
}

type voiceSpamState struct {
	actions             []time.Time
	warned              bool
	warnedAt            time.Time
	actionsAfterWarning int
}

type VoiceSpamDecision int

const (
	VoiceSpamAllowed VoiceSpamDecision = iota
	VoiceSpamWarn
	VoiceSpamTimeout
)

type PendingChannelDelete struct {
	AdminID    string
	ChannelIDs []string
	CreatedAt  time.Time
}

type SyncCounters struct {
	VIPMasuk      int
	VIPKeluar     int
	PenjaraMasuk  int
	PenjaraKeluar int
}

type AntiSpamService struct {
	mu               sync.Mutex
	chatStates       map[string]*chatSpamState
	chatStrikes      map[string]chatStrikeState
	chatTimeouts     map[string]chatStrikeState
	chatPenaltyUntil map[string]time.Time
	sbEvents         map[string][]time.Time
	sbPenaltyUntil   map[string]time.Time
	voiceStates      map[string]*voiceSpamState
	rulesCooldown    map[string]time.Time
	triggerCooldown  map[string]time.Time
	pendingDeletes   map[string]PendingChannelDelete
	syncCounters     SyncCounters
}

func NewAntiSpamService() *AntiSpamService {
	return &AntiSpamService{
		chatStates:       make(map[string]*chatSpamState),
		chatStrikes:      make(map[string]chatStrikeState),
		chatTimeouts:     make(map[string]chatStrikeState),
		chatPenaltyUntil: make(map[string]time.Time),
		sbEvents:         make(map[string][]time.Time),
		sbPenaltyUntil:   make(map[string]time.Time),
		voiceStates:      make(map[string]*voiceSpamState),
		rulesCooldown:    make(map[string]time.Time),
		triggerCooldown:  make(map[string]time.Time),
		pendingDeletes:   make(map[string]PendingChannelDelete),
	}
}

func (s *AntiSpamService) RecordVoiceAction(key string, now time.Time) VoiceSpamDecision {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, ok := s.voiceStates[key]
	if !ok {
		state = &voiceSpamState{}
		s.voiceStates[key] = state
	}

	validActions := state.actions[:0]
	for _, actionAt := range state.actions {
		if now.Sub(actionAt) <= VoiceSpamActionWindow {
			validActions = append(validActions, actionAt)
		}
	}
	state.actions = append(validActions, now)

	if state.warned && now.Sub(state.warnedAt) > VoiceSpamFollowUpWindow {
		state.warned = false
		state.actionsAfterWarning = 0
		state.actions = []time.Time{now}
	}

	if state.warned {
		state.actionsAfterWarning++
		if state.actionsAfterWarning >= VoiceSpamFollowUpActions {
			delete(s.voiceStates, key)
			return VoiceSpamTimeout
		}
		return VoiceSpamAllowed
	}

	if len(state.actions) >= VoiceSpamActionLimit {
		state.warned = true
		state.warnedAt = now
		return VoiceSpamWarn
	}
	return VoiceSpamAllowed
}

func (s *AntiSpamService) IsChatPenaltyActive(key string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	until, ok := s.chatPenaltyUntil[key]
	if !ok {
		return false
	}
	if now.Before(until) {
		return true
	}
	delete(s.chatPenaltyUntil, key)
	return false
}

func (s *AntiSpamService) RecordChat(key, content string, now time.Time) ChatSpamDecision {
	s.mu.Lock()
	defer s.mu.Unlock()

	normalized := strings.ToLower(strings.TrimSpace(content))
	state, ok := s.chatStates[key]
	if !ok {
		state = &chatSpamState{duplicateContent: normalized}
		s.chatStates[key] = state
	}

	filteredFlood := state.floodEvents[:0]
	for _, t := range state.floodEvents {
		if now.Sub(t) <= ChatFloodWindow {
			filteredFlood = append(filteredFlood, t)
		}
	}
	state.floodEvents = append(filteredFlood, now)

	if normalized == "" {
		state.duplicateContent = ""
		state.duplicateEvents = nil
	} else if state.duplicateContent == normalized {
		filteredDup := state.duplicateEvents[:0]
		for _, t := range state.duplicateEvents {
			if now.Sub(t) <= ChatDuplicateWindow {
				filteredDup = append(filteredDup, t)
			}
		}
		state.duplicateEvents = append(filteredDup, now)
	} else {
		state.duplicateContent = normalized
		state.duplicateEvents = []time.Time{now}
	}

	if len(state.floodEvents) > ChatFloodLimit {
		return ChatSpamFlood
	}
	if normalized != "" && len(state.duplicateEvents) >= ChatDuplicateLimit {
		return ChatSpamDuplicate
	}
	return ChatSpamAllowed
}

func (s *AntiSpamService) ClearChatState(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.chatStates, key)
}

func (s *AntiSpamService) NextStrike(key string, now time.Time) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	next := 1
	if existing, ok := s.chatStrikes[key]; ok && now.Before(existing.resetAt) {
		next = existing.count + 1
	}
	if next >= 2 {
		delete(s.chatStrikes, key)
	} else {
		s.chatStrikes[key] = chatStrikeState{count: next, resetAt: now.Add(ChatStrikeResetAfter)}
	}
	return next
}

func (s *AntiSpamService) SetChatPenalty(key string, until time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.chatPenaltyUntil[key] = until
}

// HasTimeoutHistory reports whether the user already received a chat timeout within the escalation window.
func (s *AntiSpamService) HasTimeoutHistory(key string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.chatTimeouts[key]
	if !ok {
		return false
	}
	if !now.Before(existing.resetAt) {
		delete(s.chatTimeouts, key)
		return false
	}
	return existing.count > 0
}

// NextTimeoutCount increments and returns the timeout escalation count for a user.
func (s *AntiSpamService) NextTimeoutCount(key string, now time.Time) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	next := 1
	if existing, ok := s.chatTimeouts[key]; ok && now.Before(existing.resetAt) {
		next = existing.count + 1
	}
	s.chatTimeouts[key] = chatStrikeState{
		count:   next,
		resetAt: now.Add(ChatTimeoutResetAfter),
	}
	return next
}

// ClearTimeoutCount resets the timeout escalation counter for a user.
func (s *AntiSpamService) ClearTimeoutCount(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.chatTimeouts, key)
}

func (s *AntiSpamService) RecordSoundboard(userID string, now time.Time) (int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var valid []time.Time
	for _, t := range s.sbEvents[userID] {
		if now.Sub(t) <= SoundboardTimeWindow {
			valid = append(valid, t)
		}
	}
	valid = append(valid, now)
	s.sbEvents[userID] = valid
	return len(valid), len(valid) >= SoundboardSpamLimit
}

func (s *AntiSpamService) ClearSoundboardUser(userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sbEvents, userID)
}

func (s *AntiSpamService) IsSoundboardPenaltyActive(userID string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	until, ok := s.sbPenaltyUntil[userID]
	if !ok {
		return false
	}
	if now.Before(until) {
		return true
	}
	delete(s.sbPenaltyUntil, userID)
	return false
}

func (s *AntiSpamService) SetSoundboardPenalty(userID string, until time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sbPenaltyUntil[userID] = until
}

func (s *AntiSpamService) CheckAndSetRulesCooldown(guildID string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if lastSent, ok := s.rulesCooldown[guildID]; ok && now.Sub(lastSent) < RulesCooldownDuration {
		return false
	}
	s.rulesCooldown[guildID] = now
	return true
}

// CheckAndSetTriggerCooldown enforces a per-key cooldown for chat triggers.
func (s *AntiSpamService) CheckAndSetTriggerCooldown(key string, duration time.Duration, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if lastSent, ok := s.triggerCooldown[key]; ok && now.Sub(lastSent) < duration {
		return false
	}
	s.triggerCooldown[key] = now
	return true
}

func (s *AntiSpamService) SavePendingDelete(token string, data PendingChannelDelete) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pendingDeletes[token] = data
}

func (s *AntiSpamService) GetPendingDelete(token string) (PendingChannelDelete, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.pendingDeletes[token]
	return data, ok
}

func (s *AntiSpamService) PopPendingDelete(token string) (PendingChannelDelete, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.pendingDeletes[token]
	if ok {
		delete(s.pendingDeletes, token)
	}
	return data, ok
}

func (s *AntiSpamService) CleanPeriodic(now time.Time) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	cleaned := 0
	for k, state := range s.chatStates {
		f := state.floodEvents[:0]
		for _, t := range state.floodEvents {
			if now.Sub(t) <= ChatFloodWindow {
				f = append(f, t)
			}
		}
		state.floodEvents = f

		d := state.duplicateEvents[:0]
		for _, t := range state.duplicateEvents {
			if now.Sub(t) <= ChatDuplicateWindow {
				d = append(d, t)
			}
		}
		state.duplicateEvents = d

		if len(state.floodEvents) == 0 && len(state.duplicateEvents) == 0 {
			delete(s.chatStates, k)
			cleaned++
		}
	}

	for k, until := range s.chatPenaltyUntil {
		if !now.Before(until) {
			delete(s.chatPenaltyUntil, k)
			cleaned++
		}
	}
	for k, st := range s.chatStrikes {
		if !now.Before(st.resetAt) {
			delete(s.chatStrikes, k)
			cleaned++
		}
	}
	for k, st := range s.chatTimeouts {
		if !now.Before(st.resetAt) {
			delete(s.chatTimeouts, k)
			cleaned++
		}
	}
	for uid, times := range s.sbEvents {
		var valid []time.Time
		for _, t := range times {
			if now.Sub(t) <= SoundboardTimeWindow {
				valid = append(valid, t)
			}
		}
		if len(valid) == 0 {
			delete(s.sbEvents, uid)
			cleaned++
		} else {
			s.sbEvents[uid] = valid
		}
	}
	for key, state := range s.voiceStates {
		if len(state.actions) == 0 || now.Sub(state.actions[len(state.actions)-1]) > VoiceSpamActionWindow {
			delete(s.voiceStates, key)
			cleaned++
		}
	}
	for k, until := range s.sbPenaltyUntil {
		if !now.Before(until) {
			delete(s.sbPenaltyUntil, k)
			cleaned++
		}
	}
	for k, lastSent := range s.rulesCooldown {
		if now.Sub(lastSent) >= RulesCooldownDuration {
			delete(s.rulesCooldown, k)
			cleaned++
		}
	}
	for k, lastSent := range s.triggerCooldown {
		if now.Sub(lastSent) >= TriggerCooldownDuration {
			delete(s.triggerCooldown, k)
			cleaned++
		}
	}
	for k, pending := range s.pendingDeletes {
		if now.Sub(pending.CreatedAt) >= PendingDeleteTTL {
			delete(s.pendingDeletes, k)
			cleaned++
		}
	}
	return cleaned
}

// RecordVIPChange tracks VIP booster role additions and removals between sync runs.
func (s *AntiSpamService) RecordVIPChange(added bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if added {
		s.syncCounters.VIPMasuk++
	} else {
		s.syncCounters.VIPKeluar++
	}
}

// RecordJailChange tracks prisoner additions and releases between sync runs.
func (s *AntiSpamService) RecordJailChange(entered bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if entered {
		s.syncCounters.PenjaraMasuk++
	} else {
		s.syncCounters.PenjaraKeluar++
	}
}

// TakeSyncCounters returns and resets the accumulated VIP and jail transition counts.
func (s *AntiSpamService) TakeSyncCounters() SyncCounters {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.syncCounters
	s.syncCounters = SyncCounters{}
	return out
}
