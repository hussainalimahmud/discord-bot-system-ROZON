package events

import (
	"fmt"
	"log"
	"time"

	"github.com/bwmarrin/discordgo"

	"rozon-go-bot/internal/commands"
	"rozon-go-bot/internal/config"
	"rozon-go-bot/internal/services"
)

const voiceGuardEmptyDuration = 2*time.Minute + 30*time.Second

// OnVoiceStateUpdate reacts immediately when somebody joins, leaves, or moves
// between voice channels. The timer is only created while the guard's channel
// is empty and is cancelled as soon as a member returns.
func (h *Handler) OnVoiceStateUpdate(s *discordgo.Session, event *discordgo.VoiceStateUpdate) {
	h.checkVoiceJoinLeaveSpam(s, event)

	if event != nil && event.VoiceState != nil && s.State != nil && s.State.User != nil && event.UserID == s.State.User.ID {
		h.CmdCtx.Guard.ConfirmJoin(event.GuildID, event.ChannelID)
	}
	for _, guildID := range h.CmdCtx.Guard.GuildIDs() {
		h.refreshVoiceGuardTimer(s, guildID)
	}
}

func (h *Handler) checkVoiceJoinLeaveSpam(s *discordgo.Session, event *discordgo.VoiceStateUpdate) {
	if event == nil || event.VoiceState == nil || event.BeforeUpdate == nil || event.UserID == "" {
		return
	}
	if event.GuildID != config.GuildID || (s.State != nil && s.State.User != nil && event.UserID == s.State.User.ID) {
		return
	}
	if event.Member != nil && event.Member.User != nil && event.Member.User.Bot {
		return
	}
	if s.State != nil {
		if member, err := s.State.Member(event.GuildID, event.UserID); err == nil && member.User != nil && member.User.Bot {
			return
		}
	}

	beforeChannelID := event.BeforeUpdate.ChannelID
	afterChannelID := event.ChannelID
	if beforeChannelID == afterChannelID || (beforeChannelID != "" && afterChannelID != "") || (beforeChannelID == "" && afterChannelID == "") {
		return
	}

	owner, tracked := h.CmdCtx.Guard.Owner(event.GuildID)
	if !tracked || owner.ChannelID == "" || (beforeChannelID != owner.ChannelID && afterChannelID != owner.ChannelID) {
		return
	}

	userID := event.UserID
	key := event.GuildID + ":" + userID
	decision := h.CmdCtx.AntiSpam.RecordVoiceAction(key, time.Now())
	switch decision {
	case services.VoiceSpamWarn:
		message := fmt.Sprintf("⚠️ <@%s>, terdeteksi terlalu sering keluar/masuk voice. Berhenti sekarang; **2 aksi keluar/masuk lagi dalam 10 detik** akan membuatmu terkena timeout 1 menit.", userID)
		if _, err := s.ChannelMessageSend(owner.ChannelID, message); err != nil {
			log.Printf("Gagal mengirim peringatan spam voice kepada %s: %v", userID, err)
		}
	case services.VoiceSpamTimeout:
		until := time.Now().Add(time.Minute)
		if err := s.GuildMemberTimeout(event.GuildID, userID, &until); err != nil {
			log.Printf("Gagal memberi timeout spam voice kepada %s: %v", userID, err)
			return
		}
		message := fmt.Sprintf("🚨 <@%s> terkena timeout 1 menit karena tetap melakukan spam keluar/masuk voice setelah peringatan.", userID)
		if _, err := s.ChannelMessageSend(owner.ChannelID, message); err != nil {
			log.Printf("Gagal mengirim pemberitahuan timeout voice kepada %s: %v", userID, err)
		}
		go sendVoiceJoinLeaveAdminLog(s, userID, owner.ChannelID)
	}
}

func (h *Handler) refreshVoiceGuardTimer(s *discordgo.Session, guildID string) {
	owner, tracked := h.CmdCtx.Guard.Owner(guildID)
	if !tracked || owner.ChannelID == "" {
		h.cancelVoiceGuardTimer(guildID)
		return
	}

	botState, err := s.State.VoiceState(guildID, s.State.User.ID)
	if err != nil || botState == nil || botState.ChannelID != owner.ChannelID {
		h.cancelVoiceGuardTimer(guildID)
		h.CmdCtx.Guard.Remove(guildID)
		return
	}

	guild, err := s.State.Guild(guildID)
	if err != nil {
		return
	}
	humanCount := 0
	for _, voiceState := range guild.VoiceStates {
		if voiceState.ChannelID != owner.ChannelID || voiceState.UserID == s.State.User.ID {
			continue
		}
		member, err := s.State.Member(guildID, voiceState.UserID)
		if err != nil {
			member, _ = s.GuildMember(guildID, voiceState.UserID)
		}
		if member != nil && !commands.IsBotTarget(member) {
			humanCount++
		}
	}

	if humanCount > 0 {
		h.cancelVoiceGuardTimer(guildID)
		return
	}

	h.voiceGuardMu.Lock()
	if h.voiceGuardTimers[guildID] == nil {
		h.voiceGuardTimers[guildID] = time.AfterFunc(voiceGuardEmptyDuration, func() {
			h.disconnectEmptyVoiceGuard(guildID, owner.ChannelID)
		})
	}
	h.voiceGuardMu.Unlock()
}

func (h *Handler) cancelVoiceGuardTimer(guildID string) {
	h.voiceGuardMu.Lock()
	if timer := h.voiceGuardTimers[guildID]; timer != nil {
		timer.Stop()
		delete(h.voiceGuardTimers, guildID)
	}
	h.voiceGuardMu.Unlock()
}

func (h *Handler) resetVoiceGuardTimers() {
	h.voiceGuardMu.Lock()
	for guildID, timer := range h.voiceGuardTimers {
		timer.Stop()
		delete(h.voiceGuardTimers, guildID)
	}
	h.voiceGuardMu.Unlock()
}

func (h *Handler) disconnectEmptyVoiceGuard(guildID, channelID string) {
	h.voiceGuardMu.Lock()
	delete(h.voiceGuardTimers, guildID)
	h.voiceGuardMu.Unlock()

	owner, tracked := h.CmdCtx.Guard.Owner(guildID)
	if !tracked || owner.ChannelID != channelID {
		return
	}
	botState, err := h.Session.State.VoiceState(guildID, h.Session.State.User.ID)
	if err != nil || botState == nil || botState.ChannelID != channelID {
		h.CmdCtx.Guard.Remove(guildID)
		return
	}
	if h.voiceChannelHasMembers(guildID, channelID) {
		return
	}
	if err := h.Session.ChannelVoiceJoinManual(guildID, "", false, false); err != nil {
		log.Printf("Gagal auto-disconnect satpam dari VC: %v", err)
		return
	}
	h.CmdCtx.Guard.Remove(guildID)
	embed := &discordgo.MessageEmbed{
		Title:       "💤 Satpam ROZON Keluar Otomatis",
		Color:       0x95A5A6,
		Description: fmt.Sprintf("Satpam otomatis keluar dari <#%s> karena tidak ada anggota member selama **2 menit 30 detik**.", channelID),
		Fields: []*discordgo.MessageEmbedField{
			{Name: "Voice Channel", Value: fmt.Sprintf("<#%s>", channelID), Inline: true},
			{Name: "Status", Value: "Standby (Auto-Disconnect)", Inline: true},
		},
		Timestamp: time.Now().Format(time.RFC3339),
	}
	if _, err := h.Session.ChannelMessageSendEmbed(config.ChannelLogAdmin, embed); err != nil {
		log.Printf("Gagal mengirim log auto-disconnect satpam ke admin: %v", err)
	}
}

func (h *Handler) voiceChannelHasMembers(guildID, channelID string) bool {
	guild, err := h.Session.State.Guild(guildID)
	if err != nil {
		return true
	}
	for _, voiceState := range guild.VoiceStates {
		if voiceState.ChannelID != channelID || voiceState.UserID == h.Session.State.User.ID {
			continue
		}
		member, err := h.Session.State.Member(guildID, voiceState.UserID)
		if err != nil {
			member, _ = h.Session.GuildMember(guildID, voiceState.UserID)
		}
		if member != nil && !commands.IsBotTarget(member) {
			return true
		}
	}
	return false
}

func sendVoiceJoinLeaveAdminLog(s *discordgo.Session, userID, channelID string) {
	embed := &discordgo.MessageEmbed{
		Title: "🚨 Pelanggaran Spam Keluar/Masuk Voice",
		Color: 0xE74C3C,
		Fields: []*discordgo.MessageEmbedField{
			{Name: "Pelaku", Value: fmt.Sprintf("<@%s>", userID), Inline: true},
			{Name: "Voice Channel", Value: fmt.Sprintf("<#%s>", channelID), Inline: true},
			{Name: "Hukuman", Value: "Timeout 1 menit", Inline: false},
		},
		Timestamp: time.Now().Format(time.RFC3339),
	}
	if _, err := s.ChannelMessageSendEmbed(config.ChannelLogAdmin, embed); err != nil {
		log.Printf("Gagal mengirim log spam keluar/masuk voice ke admin: %v", err)
	}
}
