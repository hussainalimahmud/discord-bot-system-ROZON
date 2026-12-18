package events

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"rozon-go-bot/internal/commands"
	"rozon-go-bot/internal/config"
	"rozon-go-bot/internal/services"
)

func (h *Handler) OnReady(s *discordgo.Session, ready *discordgo.Ready) {
	log.Printf("Bot %s online!", ready.User.String())
	h.announceCurrentUpdate(s)
	h.restoreTicketTracking(s)

	// Owner satpam hanya disimpan di RAM. Setelah session Discord baru,
	// jangan gunakan identitas pemanggil dari session sebelumnya.
	h.resetVoiceGuardTimers()
	if resetCount := h.CmdCtx.Guard.Reset(); resetCount > 0 {
		log.Printf("Status penjaga voice direset untuk %d guild saat bot online.", resetCount)
	}

	h.registerOnce.Do(func() {
		registered, err := s.ApplicationCommandBulkOverwrite(s.State.User.ID, config.GuildID, commands.ApplicationCommands())
		if err != nil {
			log.Printf("Error sinkronisasi command: %v", err)
			return
		}
		log.Printf("Sinkronisasi %d command slash berhasil di guild %s!", len(registered), config.GuildID)
	})
}

func (h *Handler) restoreTicketTracking(s *discordgo.Session) {
	channels, err := s.GuildChannels(config.GuildID)
	if err != nil {
		log.Printf("Gagal memeriksa tiket yang sudah ada saat bot online: %v", err)
		return
	}
	for _, channel := range channels {
		if channel.Type != discordgo.ChannelTypeGuildText || !strings.HasPrefix(channel.Name, "tiket-") || h.CmdCtx.Tickets.IsTracked(channel.ID) {
			continue
		}
		if err := h.CmdCtx.Tickets.Track(channel.ID, time.Now()); err != nil {
			log.Printf("Gagal memulihkan pelacakan tiket %s: %v", channel.ID, err)
		}
	}
}

func (h *Handler) startDeadlineChecker() {
	ticker := time.NewTicker(1 * time.Minute)
	go func() {
		for range ticker.C {
			loc, err := time.LoadLocation("Asia/Jakarta")
			if err != nil {
				loc = time.Local
			}
			now := time.Now().In(loc)

			due, err := h.CmdCtx.Reminders.ListDue(now)
			if err != nil {
				continue
			}

			var expiredIDs []string
			for _, r := range due {
				var sendErr error

				if r.IsPublic {
					embed := &discordgo.MessageEmbed{
						Title:       "📢 PENGUMUMAN JADWAL!",
						Description: fmt.Sprintf("## **%s**", r.Task),
						Color:       0xF1C40F,
						Fields: []*discordgo.MessageEmbedField{
							{Name: "📅 Tanggal", Value: now.Format("02 January 2006"), Inline: true},
							{Name: "👤 Pembuat", Value: fmt.Sprintf("<@%s>", r.UserID), Inline: true},
						},
						Footer:    &discordgo.MessageEmbedFooter{Text: "ROZON • Pengingat Jadwal Publik"},
						Timestamp: now.Format(time.RFC3339),
					}
					_, sendErr = h.Session.ChannelMessageSendComplex(config.ChannelPengumuman, &discordgo.MessageSend{
						Content: "@everyone",
						Embeds:  []*discordgo.MessageEmbed{embed},
					})
				} else {
					embed := &discordgo.MessageEmbed{
						Title: "⏰ Pengingat Privat (Selesai)",
						Color: 0x3498DB,
						Fields: []*discordgo.MessageEmbedField{
							{Name: "Jadwal:", Value: fmt.Sprintf("```\n%s\n```", r.Task), Inline: false},
							{Name: "Tanggal:", Value: now.Format("02 January 2006"), Inline: true},
							{Name: "Pemilik:", Value: fmt.Sprintf("<@%s>", r.UserID), Inline: true},
						},
						Footer:    &discordgo.MessageEmbedFooter{Text: "Status: Selesai Tepat Waktu"},
						Timestamp: now.Format(time.RFC3339),
					}
					_, sendErr = h.Session.ChannelMessageSendEmbed(config.ChannelLogAdmin, embed)
				}
				if sendErr != nil {
					log.Printf("Gagal mengirim pengingat %d; akan dicoba lagi: %v", r.ID, sendErr)
					continue
				}
				expiredIDs = append(expiredIDs, fmt.Sprintf("%d", r.ID))
			}

			if len(expiredIDs) > 0 {
				if err := h.CmdCtx.Reminders.DeleteByIDs(expiredIDs); err != nil {
					log.Printf("Gagal menghapus pengingat yang sudah terkirim: %v", err)
				}
			}
		}
	}()
}

func (h *Handler) startAutoPromotionChecker() {
	ticker := time.NewTicker(24 * time.Hour)
	go func() {
		time.Sleep(30 * time.Second)
		h.runPromotionScan()
		for range ticker.C {
			h.runPromotionScan()
		}
	}()
}

func (h *Handler) runPromotionScan() {
	startedAt := time.Now()
	log.Println("[Sinkronisasi] Memulai penyesuaian role untuk semua member...")

	userPoints := h.CmdCtx.Points.GetAllPoints()
	jailedSet := make(map[string]bool)
	jailedListOK := false
	if prisoners, err := h.CmdCtx.PrisonerRepo.ListAll(); err == nil {
		jailedListOK = true
		for _, p := range prisoners {
			jailedSet[p.UserID] = true
		}
	} else {
		log.Printf("[Sinkronisasi] Gagal memuat daftar tahanan, fallback cek per member: %v", err)
	}
	var permVIPSet map[string]bool
	if h.CmdCtx.VIPRepo != nil {
		if vips, err := h.CmdCtx.VIPRepo.ListAll(); err == nil {
			permVIPSet = vips
		} else {
			log.Printf("[Sinkronisasi] Gagal memuat daftar VIP permanen: %v", err)
		}
	}

	legID := config.LegendRoleID
	vetID := config.VeteranRoleID
	senID := config.SeniorRoleID

	checkedCount := 0
	karmaUpdated := 0
	naikSenior := 0
	naikVeteran := 0
	naikLegend := 0
	scanVIPMasuk := 0
	vipBertahan := 0
	scanVIPKeluar := 0
	penjaraBertahan := 0

	after := ""
	for {
		page, err := h.Session.GuildMembers(config.GuildID, after, 1000)
		if err != nil {
			log.Printf("[Sinkronisasi] Gagal membaca daftar member: %v", err)
			return
		}
		if len(page) == 0 {
			break
		}

		for _, member := range page {
			if member.User == nil || member.User.Bot {
				continue
			}
			checkedCount++

			isJailed := jailedSet[member.User.ID]
			if !jailedListOK {
				if jailed, err := h.CmdCtx.PrisonerRepo.Exists(member.User.ID); err == nil && jailed {
					isJailed = true
				}
			}

			hasVIPRole := services.ContainsString(member.Roles, config.BoosterRoleID)
			if isJailed {
				penjaraBertahan++
				if hasVIPRole {
					if err := h.Session.GuildMemberRoleRemove(config.GuildID, member.User.ID, config.BoosterRoleID); err == nil {
						scanVIPKeluar++
						time.Sleep(250 * time.Millisecond)
					}
				}
				continue
			}

			shouldHaveVIP := (member.PremiumSince != nil) || permVIPSet[member.User.ID]
			if shouldHaveVIP && !hasVIPRole {
				if err := h.Session.GuildMemberRoleAdd(config.GuildID, member.User.ID, config.BoosterRoleID); err == nil {
					scanVIPMasuk++
					time.Sleep(250 * time.Millisecond)
				}
			} else if !shouldHaveVIP && hasVIPRole {
				if err := h.Session.GuildMemberRoleRemove(config.GuildID, member.User.ID, config.BoosterRoleID); err == nil {
					scanVIPKeluar++
					time.Sleep(250 * time.Millisecond)
				}
			} else if shouldHaveVIP && hasVIPRole {
				vipBertahan++
			}

			pts, ok := userPoints[member.User.ID]
			if !ok {
				_ = h.CmdCtx.Points.EnsureUser(member.User.ID)
				pts = 0
			}

			targetIdx := h.CmdCtx.Roles.KarmaTierIndex(pts)
			if targetIdx >= 0 && targetIdx < len(config.KarmaRoleIDs) {
				targetRole := config.KarmaRoleIDs[targetIdx]
				if !services.ContainsString(member.Roles, targetRole) {
					for idx, rID := range config.KarmaRoleIDs {
						if idx != targetIdx && services.ContainsString(member.Roles, rID) {
							_ = h.Session.GuildMemberRoleRemove(config.GuildID, member.User.ID, rID)
						}
					}
					if err := h.Session.GuildMemberRoleAdd(config.GuildID, member.User.ID, targetRole); err == nil {
						karmaUpdated++
						time.Sleep(500 * time.Millisecond)
					}
				}
			}

			if member.JoinedAt.IsZero() {
				continue
			}

			hariGabung := time.Since(member.JoinedAt).Hours() / 24
			var targetPangkat string
			switch {
			case hariGabung >= 730:
				targetPangkat = legID
			case hariGabung >= 365:
				targetPangkat = vetID
			case hariGabung >= 90:
				targetPangkat = senID
			}

			roleChanged := false
			for _, tierID := range []string{legID, vetID, senID} {
				if tierID != "" && services.ContainsString(member.Roles, tierID) && tierID != targetPangkat {
					if err := h.Session.GuildMemberRoleRemove(config.GuildID, member.User.ID, tierID); err == nil {
						roleChanged = true
					}
				}
			}
			if targetPangkat != "" && !services.ContainsString(member.Roles, targetPangkat) {
				if err := h.Session.GuildMemberRoleAdd(config.GuildID, member.User.ID, targetPangkat); err == nil {
					roleChanged = true
					switch targetPangkat {
					case senID:
						naikSenior++
					case vetID:
						naikVeteran++
					case legID:
						naikLegend++
					}
				}
			}

			if roleChanged {
				time.Sleep(500 * time.Millisecond)
			}
		}

		if len(page) < 1000 {
			break
		}
		after = page[len(page)-1].User.ID
	}

	counters := h.CmdCtx.AntiSpam.TakeSyncCounters()
	vipMasuk := counters.VIPMasuk + scanVIPMasuk
	vipKeluar := counters.VIPKeluar + scanVIPKeluar

	log.Printf("[Sinkronisasi] Selesai (%s) — Diperiksa: %d member | Karma berubah: %d", time.Since(startedAt).Round(time.Millisecond), checkedCount, karmaUpdated)
	log.Printf("[Sinkronisasi] Naik Pangkat — Senior: %d | Veteran: %d | Legend: %d", naikSenior, naikVeteran, naikLegend)
	log.Printf("[Sinkronisasi] Role VIP — Masuk: %d | Bertahan: %d | Keluar: %d", vipMasuk, vipBertahan, vipKeluar)
	log.Printf("[Sinkronisasi] Role Penjara — Masuk: %d | Bertahan: %d | Keluar: %d", counters.PenjaraMasuk, penjaraBertahan, counters.PenjaraKeluar)
}

func (h *Handler) startPrisonerReleaseChecker() {
	go func() {
		ticker := time.NewTicker(60 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			due, err := h.CmdCtx.PrisonerRepo.ListDue(time.Now().Unix())
			if err != nil {
				continue
			}
			for _, p := range due {
				roles := p.SavedRoleIDs()
				isPermVIP := false
				if h.CmdCtx.VIPRepo != nil {
					isPermVIP, _ = h.CmdCtx.VIPRepo.Exists(p.UserID)
				}
				vipAdded, vipRemoved, err := h.CmdCtx.Roles.RestorePrisonerRoles(h.Session, config.GuildID, p.UserID, roles, isPermVIP)
				if err != nil {
					log.Printf("Gagal mengembalikan role tahanan %s saat bebas otomatis: %v", p.UserID, err)
					continue
				}
				if vipAdded {
					h.CmdCtx.AntiSpam.RecordVIPChange(true)
				} else if vipRemoved {
					h.CmdCtx.AntiSpam.RecordVIPChange(false)
				}
				if err := h.CmdCtx.PrisonerRepo.Delete(p.UserID); err != nil {
					log.Printf("Gagal menghapus data tahanan %s: %v", p.UserID, err)
				} else {
					h.CmdCtx.AntiSpam.RecordJailChange(false)
					log.Printf("Member %s telah bebas otomatis dari penjara.", p.UserID)
				}
			}
		}
	}()
}

func (h *Handler) startTicketCleanupChecker() {
	go func() {
		ticker := time.NewTicker(services.TicketCleanupInterval)
		defer ticker.Stop()

		for range ticker.C {
			for _, chID := range h.CmdCtx.Tickets.Expired(time.Now()) {
				if _, err := h.Session.ChannelDelete(chID); err != nil {
					if restErr, ok := err.(*discordgo.RESTError); ok && restErr.Response != nil && restErr.Response.StatusCode == http.StatusNotFound {
						if removeErr := h.CmdCtx.Tickets.Remove(chID); removeErr != nil {
							log.Printf("Gagal menghapus catatan tiket yang sudah tidak ada %s: %v", chID, removeErr)
						}
						continue
					}
					log.Printf("Gagal menghapus tiket tidak aktif %s; akan dicoba lagi: %v", chID, err)
					continue
				}
				if err := h.CmdCtx.Tickets.Remove(chID); err != nil {
					log.Printf("Gagal menghapus catatan aktivitas tiket %s: %v", chID, err)
				}
			}
		}
	}()
}

func (h *Handler) startChatCleanupLoop() {
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			h.CmdCtx.AntiSpam.CleanPeriodic(time.Now())
		}
	}()
}

func (h *Handler) startMaintenanceScheduler() {
	go func() {
		time.Sleep(10 * time.Second)
		h.runMaintenance()

		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			h.runMaintenance()
		}
	}()
}

func (h *Handler) runMaintenance() {
	log.Println("[Maintenance] Memulai pembersihan data sementara otomatis (24 jam)...")
	totalCleaned := h.CmdCtx.AntiSpam.CleanPeriodic(time.Now())
	for _, guildID := range h.CmdCtx.Guard.GuildIDs() {
		botState, err := h.Session.State.VoiceState(guildID, h.Session.State.User.ID)
		if err != nil || botState == nil || botState.ChannelID == "" {
			if h.CmdCtx.Guard.Remove(guildID) {
				totalCleaned++
			}
		}
	}

	for _, chID := range h.CmdCtx.Tickets.ChannelIDs() {
		if _, err := h.Session.Channel(chID); err != nil {
			if restErr, ok := err.(*discordgo.RESTError); ok && restErr.Response != nil && restErr.Response.StatusCode == http.StatusNotFound {
				if removeErr := h.CmdCtx.Tickets.Remove(chID); removeErr != nil {
					log.Printf("[Maintenance] Gagal membersihkan catatan tiket %s: %v", chID, removeErr)
				} else {
					totalCleaned++
				}
			}
		}
	}

	log.Printf("[Maintenance] Selesai. %d data sementara dibersihkan.", totalCleaned)
}
