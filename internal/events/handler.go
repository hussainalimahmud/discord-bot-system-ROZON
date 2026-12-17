package events

import (
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"

	"rozon-go-bot/internal/commands"
	"rozon-go-bot/internal/services"
)

type Handler struct {
	Session          *discordgo.Session
	CmdCtx           *commands.Context
	TextFilter       *services.TextFilterService
	registerOnce     sync.Once
	voiceGuardMu     sync.Mutex
	voiceGuardTimers map[string]*time.Timer
	updateAnnounceMu sync.Mutex
}

func NewHandler(session *discordgo.Session, cmdCtx *commands.Context, textFilter *services.TextFilterService) *Handler {
	return &Handler{
		Session:          session,
		CmdCtx:           cmdCtx,
		TextFilter:       textFilter,
		voiceGuardTimers: make(map[string]*time.Timer),
	}
}

func (h *Handler) Register() {
	h.Session.AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		_ = s.UpdateGameStatus(0, "g!aturan")
	})
	h.Session.AddHandler(h.OnReady)
	h.Session.AddHandler(h.OnInteractionCreate)
	h.Session.AddHandler(h.OnGuildMemberAdd)
	h.Session.AddHandler(h.OnGuildMemberUpdate)
	h.Session.AddHandler(h.OnMessageCreate)
	h.Session.AddHandler(h.OnChannelDelete)
	h.Session.AddHandler(h.OnVoiceStateUpdate)
	h.Session.AddHandler(h.OnSoundboardSpamCheck)
}

func (h *Handler) StartBackgroundTasks() {
	h.startDeadlineChecker()
	h.startAutoPromotionChecker()
	h.startPrisonerReleaseChecker()
	h.startTicketCleanupChecker()
	h.startChatCleanupLoop()
	h.startMaintenanceScheduler()
}
