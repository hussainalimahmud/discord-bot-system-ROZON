package events

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"rozon-go-bot/internal/config"
)

func (h *Handler) announceCurrentUpdate(s *discordgo.Session) {
	h.updateAnnounceMu.Lock()
	defer h.updateAnnounceMu.Unlock()

	announced, err := h.CmdCtx.UpdateRepo.WasAnnounced(config.BotVersion)
	if err != nil {
		log.Printf("Gagal memeriksa status pengumuman versi %s: %v", config.BotVersion, err)
		return
	}
	if announced {
		return
	}

	marker := config.UpdateMarker()
	if messages, err := s.ChannelMessages(config.ChannelPengumuman, 100, "", "", ""); err == nil {
		for _, message := range messages {
			if message.Author == nil || s.State.User == nil || message.Author.ID != s.State.User.ID {
				continue
			}
			for _, embed := range message.Embeds {
				if embed.Footer != nil && strings.Contains(embed.Footer.Text, marker) {
					if err := h.CmdCtx.UpdateRepo.RecordAnnouncement(config.BotVersion, message.ID, time.Now()); err != nil {
						log.Printf("Gagal mencatat pengumuman versi %s yang sudah ada: %v", config.BotVersion, err)
					}
					return
				}
			}
		}
	} else {
		log.Printf("Gagal mencari pengumuman versi %s sebelumnya: %v", config.BotVersion, err)
	}

	var embed *discordgo.MessageEmbed
	hasAny, err := h.CmdCtx.UpdateRepo.HasAnyAnnouncement()
	if err != nil {
		log.Printf("Gagal memeriksa riwayat pengumuman bot: %v", err)
		return
	}

	if !hasAny {
		embed = &discordgo.MessageEmbed{
			Title:       "🎉 Bot ROZON Telah Ditambahkan!",
			Description: fmt.Sprintf("Bot ROZON resmi aktif dan siap digunakan di server ini pada versi **%s**.", config.BotVersion),
			Color:       0x2ECC71,
			Fields: []*discordgo.MessageEmbedField{
				{Name: "Versi Awal", Value: config.BotVersion, Inline: true},
				{Name: "Panduan", Value: "Gunakan `/info_bot` untuk melihat daftar fitur dan perintah yang tersedia.", Inline: false},
			},
			Footer:    &discordgo.MessageEmbedFooter{Text: "ROZON • " + marker},
			Timestamp: time.Now().Format(time.RFC3339),
		}
	} else {
		var notes strings.Builder
		for _, note := range config.UpdateNotes {
			fmt.Fprintf(&notes, "• %s\n", note)
		}
		embed = &discordgo.MessageEmbed{
			Title:       "🚀 Pembaruan Bot ROZON",
			Description: fmt.Sprintf("Bot sekarang berjalan pada versi **%s**.", config.BotVersion),
			Color:       0x5865F2,
			Fields: []*discordgo.MessageEmbedField{
				{Name: "Versi sebelumnya", Value: config.PreviousBotVersion, Inline: true},
				{Name: "Jenis update", Value: config.UpdateType, Inline: true},
				{Name: "Yang diperbarui", Value: notes.String(), Inline: false},
			},
			Footer:    &discordgo.MessageEmbedFooter{Text: "ROZON • " + marker},
			Timestamp: time.Now().Format(time.RFC3339),
		}
	}

	message, err := s.ChannelMessageSendEmbed(config.ChannelPengumuman, embed)
	if err != nil {
		log.Printf("Gagal mengirim pengumuman versi %s: %v", config.BotVersion, err)
		return
	}
	if err := h.CmdCtx.UpdateRepo.RecordAnnouncement(config.BotVersion, message.ID, time.Now()); err != nil {
		log.Printf("Pengumuman versi %s terkirim, tetapi gagal dicatat ke database: %v", config.BotVersion, err)
	}
}
