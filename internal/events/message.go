package events

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"rozon-go-bot/internal/commands"
	"rozon-go-bot/internal/config"
	"rozon-go-bot/internal/models"
	"rozon-go-bot/internal/services"
)

func (h *Handler) OnMessageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author == nil || m.Author.Bot || m.GuildID == "" {
		return
	}

	now := time.Now()
	if err := h.CmdCtx.Tickets.TouchIfTracked(m.ChannelID, now); err != nil {
		log.Printf("Gagal memperbarui aktivitas tiket %s: %v", m.ChannelID, err)
	}

	spamKey := fmt.Sprintf("%s:%s", m.GuildID, m.Author.ID)
	if m.ChannelID != config.ChannelBotCommand && !h.CmdCtx.AntiSpam.IsChatPenaltyActive(spamKey, now) {
		decision := h.CmdCtx.AntiSpam.RecordChat(spamKey, m.Content, now)
		if decision != services.ChatSpamAllowed {
			var timeoutDur time.Duration
			var pointPenalty int64
			var spamLabel string
			switch decision {
			case services.ChatSpamFlood:
				timeoutDur = 30 * time.Second
				pointPenalty = 5
				spamLabel = "flood"
			case services.ChatSpamDuplicate:
				timeoutDur = 60 * time.Second
				pointPenalty = 10
				spamLabel = "duplicate"
			}

			h.CmdCtx.AntiSpam.ClearChatState(spamKey)
			if !h.CmdCtx.AntiSpam.HasTimeoutHistory(spamKey, now) {
				strike := h.CmdCtx.AntiSpam.NextStrike(spamKey, now)
				if strike == 1 {
					if err := s.ChannelMessageDelete(m.ChannelID, m.ID); err != nil {
						log.Printf("Gagal menghapus pesan spam pertama: %v", err)
					}
					_, _ = s.ChannelMessageSend(
						m.ChannelID,
						fmt.Sprintf("⚠️ <@%s>, terdeteksi spam %s. Ini peringatan pertama. Jika mengulang dalam 5 menit, kamu akan terkena timeout dan pengurangan poin.", m.Author.ID, spamLabel),
					)
					return
				}
			}

			timeoutCount := h.CmdCtx.AntiSpam.NextTimeoutCount(spamKey, now)
			if timeoutCount >= services.ChatJailThreshold {
				if err := s.ChannelMessageDelete(m.ChannelID, m.ID); err != nil {
					log.Printf("Gagal menghapus pesan chat yang terdeteksi spam: %v", err)
				}

				newPoints, err := h.CmdCtx.Points.AddPoints(m.Author.ID, -pointPenalty)
				pointText := " Poin gagal diperbarui."
				if err == nil {
					pointText = fmt.Sprintf(" Poin dikurangi %d (sisa poin: %d).", pointPenalty, newPoints)
				} else {
					log.Printf("Gagal mengurangi poin anti-spam chat: %v", err)
				}

				if autoJailSpammer(h.CmdCtx, s, m.GuildID, m.Author.ID, now) {
					h.CmdCtx.AntiSpam.ClearTimeoutCount(spamKey)
					_, _ = s.ChannelMessageSend(
						m.ChannelID,
						fmt.Sprintf("⛓️ <@%s> tetap spam setelah **%d kali timeout**! Kamu otomatis masuk **Penjara selama 1 hari**.%s", m.Author.ID, services.ChatJailThreshold, pointText),
					)
					sendSpamJailAdminLog(s, m.Author.ID, m.ChannelID, spamLabel, pointPenalty)
					return
				}
			}

			h.CmdCtx.AntiSpam.SetChatPenalty(spamKey, now.Add(timeoutDur))
			until := now.Add(timeoutDur)
			if err := s.GuildMemberTimeout(m.GuildID, m.Author.ID, &until); err != nil {
				log.Printf("Gagal memberi timeout anti-spam chat: %v", err)
			}
			if err := s.ChannelMessageDelete(m.ChannelID, m.ID); err != nil {
				log.Printf("Gagal menghapus pesan chat yang terdeteksi spam: %v", err)
			}

			newPoints, err := h.CmdCtx.Points.AddPoints(m.Author.ID, -pointPenalty)
			pointText := " Poin gagal diperbarui."
			if err == nil {
				_ = h.CmdCtx.Roles.SyncKarmaRole(s, m.GuildID, m.Author.ID, newPoints)
				pointText = fmt.Sprintf(" Poin dikurangi %d (sisa poin: %d).", pointPenalty, newPoints)
			} else {
				log.Printf("Gagal mengurangi poin anti-spam chat: %v", err)
			}

			_, _ = s.ChannelMessageSend(
				m.ChannelID,
				fmt.Sprintf("🚨 <@%s>, jangan spam chat! Deteksi %s. Kamu terkena Timeout %d detik (**ke-%d/%d** sebelum Penjara 1 hari).%s", m.Author.ID, spamLabel, int64(timeoutDur.Seconds()), timeoutCount, services.ChatJailThreshold, pointText),
			)
			sendSpamAdminLog(s, m.Author.ID, m.ChannelID, spamLabel, int64(timeoutDur.Seconds()), pointPenalty, timeoutCount)
			return
		}
	}

	analysis := h.TextFilter.Analyze(m.Content)

	oldPoints, newPoints, err := h.CmdCtx.Points.RecordMessage(m.Author.ID, analysis.IsToxic)
	if err != nil {
		log.Printf("gagal update database user %s: %v", m.Author.ID, err)
		return
	}

	if analysis.IsToxic {
		if _, err := s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("⚠️ Waduh <@%s>, bahasanya dijaga ya! Poin dikurangi 1.", m.Author.ID)); err != nil {
			log.Printf("gagal mengirim warning toxic: %v", err)
		}
		if err := sendToxicAdminLog(s, m); err != nil {
			log.Printf("gagal mengirim log admin: %v", err)
		}
	}

	if h.CmdCtx.Roles.KarmaTierIndex(oldPoints) != h.CmdCtx.Roles.KarmaTierIndex(newPoints) {
		if err := h.CmdCtx.Roles.SyncKarmaRole(s, m.GuildID, m.Author.ID, newPoints); err != nil {
			log.Printf("gagal update karma role: %v", err)
		}
	}

	isDiscussionChannel := m.ChannelID == config.ChannelTempatDiskusi
	switch {
	case !isDiscussionChannel && analysis.IsPing:
		if isAdminMessageAuthor(s, m) || h.CmdCtx.AntiSpam.CheckAndSetTriggerCooldown("ping:"+m.GuildID, services.TriggerCooldownDuration, now) {
			_, _ = s.ChannelMessageSend(m.ChannelID, "CIIIHUUUYYY!!!")
		}
	case !isDiscussionChannel && analysis.IsLogin:
		if isAdminMessageAuthor(s, m) || h.CmdCtx.AntiSpam.CheckAndSetTriggerCooldown("everyone:"+m.GuildID, services.TriggerCooldownDuration, now) {
			_, _ = s.ChannelMessageSend(m.ChannelID, "@everyone Sudah Waktunya Log in.")
		}
	case !isDiscussionChannel && analysis.IsNobar:
		if isAdminMessageAuthor(s, m) || h.CmdCtx.AntiSpam.CheckAndSetTriggerCooldown("everyone:"+m.GuildID, services.TriggerCooldownDuration, now) {
			_, _ = s.ChannelMessageSend(m.ChannelID, "@everyone Chom.... Kita NoBar Bareng.")
		}
	case !isDiscussionChannel && analysis.IsRules:
		if isAdminMessageAuthor(s, m) || h.CmdCtx.AntiSpam.CheckAndSetRulesCooldown(m.GuildID, now) {
			if _, err := s.ChannelMessageSendEmbed(m.ChannelID, commands.GetRulesEmbed()); err != nil {
				log.Printf("Gagal mengirim embed rules via chat: %v", err)
			}
		}
	case analysis.IsGreeting:
		_, _ = s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("Halo, Bro <@%s> 😎 !", m.Author.ID))
	case analysis.IsFarewell:
		_, _ = s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("Ogey, <@%s>!, bye👋", m.Author.ID))
	}
}

func sendToxicAdminLog(s *discordgo.Session, m *discordgo.MessageCreate) error {
	content := m.Content
	if len(content) > 950 {
		content = content[:947] + "..."
	}
	embed := &discordgo.MessageEmbed{
		Title: "🚨 Laporan Perilaku Buruk",
		Color: 0xED4245,
		Fields: []*discordgo.MessageEmbedField{
			{Name: "Pelaku", Value: fmt.Sprintf("<@%s>", m.Author.ID), Inline: true},
			{Name: "Channel", Value: fmt.Sprintf("<#%s>", m.ChannelID), Inline: true},
			{Name: "Isi Pesan", Value: fmt.Sprintf("```%s```", content), Inline: false},
		},
		Footer: &discordgo.MessageEmbedFooter{Text: fmt.Sprintf("ID User: %s", m.Author.ID)},
	}
	_, err := s.ChannelMessageSendEmbed(config.ChannelLogAdmin, embed)
	return err
}

func isAdminMessageAuthor(s *discordgo.Session, m *discordgo.MessageCreate) bool {
	if m.Member != nil {
		return commands.HasAdminAccessMember(m.Member)
	}
	if member, err := s.GuildMember(m.GuildID, m.Author.ID); err == nil {
		return commands.HasAdminAccessMember(member)
	}
	return false
}

// autoJailSpammer jails a repeat spammer for 1 day while preserving their previous roles.
func autoJailSpammer(ctx *commands.Context, s *discordgo.Session, guildID, userID string, now time.Time) bool {
	if exists, err := ctx.PrisonerRepo.Exists(userID); err != nil || exists {
		return false
	}

	targetMember, err := s.GuildMember(guildID, userID)
	if err != nil {
		log.Printf("Gagal mengambil data member untuk auto-penjara %s: %v", userID, err)
		return false
	}
	if commands.IsBotTarget(targetMember) || commands.IsAdminBesarMember(targetMember) {
		return false
	}

	var saved []string
	for _, r := range targetMember.Roles {
		if r != config.CriminalRoleID {
			saved = append(saved, r)
		}
	}

	jailedBy := "SYSTEM"
	if s.State != nil && s.State.User != nil && s.State.User.ID != "" {
		jailedBy = s.State.User.ID
	}

	releaseAt := now.Add(24 * time.Hour).Unix()
	p := models.Prisoner{
		UserID:     userID,
		SavedRoles: strings.Join(saved, ","),
		JailedBy:   jailedBy,
		JailedAt:   now.Unix(),
		ReleaseAt:  &releaseAt,
	}
	if err := ctx.PrisonerRepo.Insert(p); err != nil {
		log.Printf("Gagal menyimpan data auto-penjara %s: %v", userID, err)
		return false
	}

	jailRoles := []string{config.CriminalRoleID}
	if _, err := s.GuildMemberEdit(guildID, userID, &discordgo.GuildMemberParams{Roles: &jailRoles}); err != nil {
		_ = ctx.PrisonerRepo.Delete(userID)
		log.Printf("Gagal menerapkan role penjara untuk %s: %v", userID, err)
		return false
	}
	if ctx.AntiSpam != nil {
		ctx.AntiSpam.RecordJailChange(true)
	}
	return true
}

func sendSpamAdminLog(s *discordgo.Session, userID, channelID, spamLabel string, timeoutSecs, pointPenalty int64, timeoutCount int) {
	embed := &discordgo.MessageEmbed{
		Title: "🚨 Pelanggaran Anti-Spam Chat",
		Color: 0xE74C3C,
		Fields: []*discordgo.MessageEmbedField{
			{Name: "Pelaku", Value: fmt.Sprintf("<@%s>", userID), Inline: true},
			{Name: "Channel", Value: fmt.Sprintf("<#%s>", channelID), Inline: true},
			{Name: "Jenis Spam", Value: spamLabel, Inline: true},
			{Name: "Hukuman", Value: fmt.Sprintf("Timeout %d detik (ke-%d/%d) & -%d Poin", timeoutSecs, timeoutCount, services.ChatJailThreshold, pointPenalty), Inline: false},
		},
		Timestamp: time.Now().Format(time.RFC3339),
	}
	if _, err := s.ChannelMessageSendEmbed(config.ChannelLogAdmin, embed); err != nil {
		log.Printf("Gagal mengirim log spam chat ke admin: %v", err)
	}
}

func sendSpamJailAdminLog(s *discordgo.Session, userID, channelID, spamLabel string, pointPenalty int64) {
	embed := &discordgo.MessageEmbed{
		Title: "⛓️ Auto-Penjara Anti-Spam Chat",
		Color: 0x992D22,
		Fields: []*discordgo.MessageEmbedField{
			{Name: "Pelaku", Value: fmt.Sprintf("<@%s>", userID), Inline: true},
			{Name: "Channel", Value: fmt.Sprintf("<#%s>", channelID), Inline: true},
			{Name: "Jenis Spam", Value: spamLabel, Inline: true},
			{Name: "Hukuman", Value: fmt.Sprintf("Penjara 1 hari (3x timeout berulang) & -%d Poin", pointPenalty), Inline: false},
		},
		Timestamp: time.Now().Format(time.RFC3339),
	}
	if _, err := s.ChannelMessageSendEmbed(config.ChannelLogAdmin, embed); err != nil {
		log.Printf("Gagal mengirim log auto-penjara spam ke admin: %v", err)
	}
}
