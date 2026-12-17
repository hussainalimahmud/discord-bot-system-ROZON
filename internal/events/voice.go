package events

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/bwmarrin/discordgo"

	"rozon-go-bot/internal/config"
)

func (h *Handler) OnSoundboardSpamCheck(s *discordgo.Session, e *discordgo.Event) {
	if e.Type != "VOICE_CHANNEL_EFFECT_SEND" {
		return
	}

	var data struct {
		UserID    string `json:"user_id"`
		GuildID   string `json:"guild_id"`
		ChannelID string `json:"channel_id"`
	}
	if err := json.Unmarshal(e.RawData, &data); err != nil {
		log.Printf("Gagal parse event soundboard: %v", err)
		return
	}
	if data.UserID == "" || data.ChannelID == "" {
		alertEmbed := &discordgo.MessageEmbed{
			Title:       "⚠️ [SYSTEM ALERT] Deteksi Soundboard Gagal",
			Description: "Struktur API Discord sepertinya berubah (`UserID` atau `ChannelID` kosong). Tolong admin cek ulang kodenya.",
			Color:       0xF1C40F,
			Timestamp:   time.Now().Format(time.RFC3339),
		}
		_, _ = s.ChannelMessageSendEmbed(config.ChannelLogAdmin, alertEmbed)
		log.Println("⚠️ [WARNING] Struktur API Discord berubah! UserID atau ChannelID kosong.")
		return
	}

	botState, err := s.State.VoiceState(data.GuildID, s.State.User.ID)
	if err != nil || botState == nil || botState.ChannelID == "" || botState.ChannelID != data.ChannelID {
		return
	}

	now := time.Now()
	_, limitReached := h.CmdCtx.AntiSpam.RecordSoundboard(data.UserID, now)

	if limitReached {
		if h.CmdCtx.AntiSpam.IsSoundboardPenaltyActive(data.UserID, now) {
			h.CmdCtx.AntiSpam.ClearSoundboardUser(data.UserID)
			return
		}
		h.CmdCtx.AntiSpam.SetSoundboardPenalty(data.UserID, now.Add(1*time.Minute))
		h.CmdCtx.AntiSpam.ClearSoundboardUser(data.UserID)

		timeoutWaktu := now.Add(1 * time.Minute)
		if err := s.GuildMemberTimeout(data.GuildID, data.UserID, &timeoutWaktu); err != nil {
			log.Printf("Gagal memberi timeout soundboard kepada %s: %v", data.UserID, err)
		}

		newPoints, err := h.CmdCtx.Points.AddPoints(data.UserID, -2)
		pointText := " Poin gagal diperbarui."
		if err != nil {
			log.Printf("Gagal mengurangi poin spam soundboard %s: %v", data.UserID, err)
		} else {
			pointText = fmt.Sprintf(" Poin dikurangi 2 (Sisa poin: %d).", newPoints)
		}

		pesanTilang := fmt.Sprintf("🚨 **TETOT!** <@%s> kena tilang Timeout 1 menit karena spam Soundboard!%s", data.UserID, pointText)
		if _, errVC := s.ChannelMessageSend(data.ChannelID, pesanTilang); errVC != nil {
			log.Printf("Gagal mengirim peringatan soundboard ke VC %s: %v", data.ChannelID, errVC)
		}

		go func(uid, cid, gid string, pts int64, ptsOK bool) {
			if ptsOK {
				_ = h.CmdCtx.Roles.SyncKarmaRole(s, gid, uid, pts)
			}
			sendSoundboardAdminLog(s, uid, cid)
		}(data.UserID, data.ChannelID, data.GuildID, newPoints, err == nil)
	}
}

func sendSoundboardAdminLog(s *discordgo.Session, userID, channelID string) {
	embed := &discordgo.MessageEmbed{
		Title: "🚨 Pelanggaran Spam Soundboard",
		Color: 0xE74C3C,
		Fields: []*discordgo.MessageEmbedField{
			{Name: "Pelaku", Value: fmt.Sprintf("<@%s>", userID), Inline: true},
			{Name: "Voice Channel", Value: fmt.Sprintf("<#%s>", channelID), Inline: true},
			{Name: "Hukuman", Value: "Timeout 1 menit & -2 Poin", Inline: false},
		},
		Timestamp: time.Now().Format(time.RFC3339),
	}
	if _, err := s.ChannelMessageSendEmbed(config.ChannelLogAdmin, embed); err != nil {
		log.Printf("Gagal mengirim log soundboard ke admin: %v", err)
	}
}
