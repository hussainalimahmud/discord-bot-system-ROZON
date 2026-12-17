package commands

import (
	"fmt"
	"log"
	"time"

	"github.com/bwmarrin/discordgo"

	"rozon-go-bot/internal/config"
	"rozon-go-bot/internal/services"
)

func HandleAdminChat(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate) {
	if !RequireAdminOrAccess(s, i) {
		return
	}
	aksi := OptionStringValue(OptionByName(i.ApplicationCommandData().Options, "aksi"))
	go LogMagangAction(s, i, "/admin_chat "+aksi)

	switch aksi {
	case "setup_tiket":
		handleSetupTicket(s, i)
	case "printer":
		handlePrinter(s, i)
	case "panggil_satpam":
		HandlePanggilBotAntispam(ctx, s, i)
	case "usir_satpam":
		HandleUsirBotAntispam(ctx, s, i)
	}
}

func handlePrinter(s *discordgo.Session, i *discordgo.InteractionCreate) {
	teks := OptionStringValue(OptionByName(i.ApplicationCommandData().Options, "teks_printer"))
	if teks == "" {
		RespondEphemeral(s, i, "❌ Teks printer tidak boleh kosong. Isi opsi teks_printer-nya ya!")
		return
	}
	Respond(s, i, fmt.Sprintf("```ansi\n\u001b[1;33m%s\u001b[0m\n```", teks), false)
}

func handleSetupTicket(s *discordgo.Session, i *discordgo.InteractionCreate) {
	embed := &discordgo.MessageEmbed{
		Title:       "📞 Pusat Bantuan",
		Description: "Butuh bantuan admin? Klik tombol di bawah ini untuk membuat tiket privat.",
		Color:       0x57F287,
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Content: "Panel tiket berhasil dimunculkan!", Flags: discordgo.MessageFlagsEphemeral},
	}); err != nil {
		log.Printf("gagal respond setup_tiket: %v", err)
		return
	}
	if _, err := s.ChannelMessageSendComplex(i.ChannelID, &discordgo.MessageSend{
		Embed:      embed,
		Components: ticketButtonComponents(),
	}); err != nil {
		log.Printf("gagal kirim panel tiket: %v", err)
	}
}

func HandlePanggilBotAntispam(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate) {
	RespondDeferred(s, i)
	if !RequireAdminOrAccess(s, i) {
		EditDeferredResponse(s, i, "❌ Kamu tidak memiliki izin akses.")
		return
	}

	vsUser, err := s.State.VoiceState(i.GuildID, i.Member.User.ID)
	if err != nil {
		EditDeferredResponse(s, i, "❌ Kamu harus masuk ke Voice Channel terlebih dahulu.")
		return
	}

	botState, err := s.State.VoiceState(i.GuildID, s.State.User.ID)
	if err == nil && botState != nil && botState.ChannelID != "" {
		if botState.ChannelID == vsUser.ChannelID {
			if _, tracked := ctx.Guard.Owner(i.GuildID); !tracked {
				ctx.Guard.SetOwner(i.GuildID, services.GuardOwner{
					IsAdminBesar: IsAdminBesarMember(i.Member),
					ChannelID:    vsUser.ChannelID,
				})
			}
			EditDeferredResponse(s, i, "🛡️ Aku sudah berada di channel ini dan siap menjaga.")
		} else {
			EditDeferredResponse(s, i, fmt.Sprintf("🛡️ Aku sedang menjaga channel lain (<#%s>). Usir aku dulu jika ingin pindah.", botState.ChannelID))
		}
		return
	}

	joinConfirmed, started := ctx.Guard.BeginJoin(i.GuildID, vsUser.ChannelID)
	if !started {
		EditDeferredResponse(s, i, "⏳ Aku sedang memproses panggilan satpam lain. Coba lagi sebentar ya.")
		return
	}

	if err := s.ChannelVoiceJoinManual(i.GuildID, vsUser.ChannelID, false, true); err != nil {
		ctx.Guard.CancelJoin(i.GuildID)
		EditDeferredResponse(s, i, fmt.Sprintf("❌ Gagal masuk Voice Channel: %v", err))
		return
	}

	select {
	case enteredTarget := <-joinConfirmed:
		if !enteredTarget {
			EditDeferredResponse(s, i, "❌ Aku tidak berhasil masuk ke Voice Channel yang kamu panggil.")
			return
		}
	case <-time.After(15 * time.Second):
		ctx.Guard.CancelJoin(i.GuildID)
		botState, err := s.State.VoiceState(i.GuildID, s.State.User.ID)
		if err != nil || botState == nil || botState.ChannelID != vsUser.ChannelID {
			EditDeferredResponse(s, i, "❌ Discord belum mengonfirmasi aku masuk ke Voice Channel itu. Coba panggil lagi sebentar ya.")
			return
		}
	}

	botState, err = s.State.VoiceState(i.GuildID, s.State.User.ID)
	if err != nil || botState == nil || botState.ChannelID != vsUser.ChannelID {
		EditDeferredResponse(s, i, "❌ Aku belum terdeteksi berada di Voice Channel itu, jadi status satpam tidak diaktifkan.")
		return
	}
	ctx.Guard.SetOwner(i.GuildID, services.GuardOwner{
		IsAdminBesar: IsAdminBesarMember(i.Member),
		ChannelID:    vsUser.ChannelID,
	})
	EditDeferredResponse(s, i, fmt.Sprintf("🛡️ Bot Anti-Spam siap! Aku sedang memantau di <#%s>.", vsUser.ChannelID))
}

func HandleUsirBotAntispam(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate) {
	RespondDeferred(s, i)
	if !RequireAdminOrAccess(s, i) {
		EditDeferredResponse(s, i, "❌ Kamu tidak memiliki izin akses.")
		return
	}

	botState, err := s.State.VoiceState(i.GuildID, s.State.User.ID)
	if err != nil || botState == nil || botState.ChannelID == "" {
		ctx.Guard.Remove(i.GuildID)
		EditDeferredResponse(s, i, "🤔 Aku sedang tidak berada di Voice Channel mana pun.")
		return
	}
	if owner, ok := ctx.Guard.Owner(i.GuildID); ok && owner.IsAdminBesar && !IsAdminBesarMember(i.Member) {
		EditDeferredResponse(s, i, "❌ Satpam ini dipanggil Admin Besar, jadi hanya Admin Besar yang boleh mengusirnya.")
		return
	}

	if err := s.ChannelVoiceJoinManual(i.GuildID, "", false, false); err != nil {
		EditDeferredResponse(s, i, fmt.Sprintf("❌ Gagal keluar dari Voice Channel: %v", err))
		return
	}
	ctx.Guard.Remove(i.GuildID)
	EditDeferredResponse(s, i, "👋 Bot Anti-Spam pamit! Sampai jumpa lagi.")
}

func HandleCreateTicketButton(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate) {
	RespondDeferredEphemeral(s, i)

	if i.Member == nil || i.Member.User == nil {
		EditDeferredResponse(s, i, "❌ Data member tidak ditemukan.")
		return
	}

	channelName := "tiket-" + services.SanitizeChannelName(DisplayNameFromInteraction(i))
	channels, err := s.GuildChannels(i.GuildID)
	if err == nil {
		for _, channel := range channels {
			if channel.Type == discordgo.ChannelTypeGuildText && channel.Name == channelName {
				EditDeferredResponse(s, i, fmt.Sprintf("Eits, kamu masih punya tiket yang belum ditutup di <#%s>! Selesaikan dulu yang itu ya.", channel.ID))
				return
			}
		}
	}

	ticketChannel, err := s.GuildChannelCreateComplex(i.GuildID, discordgo.GuildChannelCreateData{
		Name: channelName,
		Type: discordgo.ChannelTypeGuildText,
		PermissionOverwrites: []*discordgo.PermissionOverwrite{
			{ID: i.GuildID, Type: discordgo.PermissionOverwriteTypeRole, Deny: discordgo.PermissionViewChannel},
			{ID: i.Member.User.ID, Type: discordgo.PermissionOverwriteTypeMember, Allow: discordgo.PermissionViewChannel | discordgo.PermissionSendMessages},
			{ID: config.AdminRoleID, Type: discordgo.PermissionOverwriteTypeRole, Allow: discordgo.PermissionViewChannel | discordgo.PermissionSendMessages},
		},
	})
	if err != nil {
		log.Printf("gagal membuat tiket: %v", err)
		EditDeferredResponse(s, i, "❌ Tiket gagal dibuat.")
		return
	}

	if err := ctx.Tickets.Track(ticketChannel.ID, time.Now()); err != nil {
		log.Printf("gagal menyimpan aktivitas tiket %s: %v", ticketChannel.ID, err)
		if _, deleteErr := s.ChannelDelete(ticketChannel.ID); deleteErr != nil {
			log.Printf("gagal menghapus tiket %s setelah pelacakan gagal: %v", ticketChannel.ID, deleteErr)
			EditDeferredResponse(s, i, fmt.Sprintf("⚠️ Tiket dibuat di <#%s>, tetapi pencatatan otomatis gagal. Hapus tiket secara manual jika sudah selesai.", ticketChannel.ID))
			return
		}
		EditDeferredResponse(s, i, "❌ Tiket gagal dibuat karena aktivitasnya tidak bisa dicatat.")
		return
	}
	EditDeferredResponse(s, i, fmt.Sprintf("✅ Tiket berhasil dibuat! Silakan ke <#%s>", ticketChannel.ID))

	_, _ = s.ChannelMessageSendComplex(ticketChannel.ID, &discordgo.MessageSend{
		Content:    fmt.Sprintf("Halo <@%s>, silakan sampaikan masalahmu di sini. Klik tombol di bawah jika urusan sudah selesai ya!", i.Member.User.ID),
		Components: closeTicketButtonComponents(),
	})
}

func HandleCloseTicketButton(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate) {
	Respond(s, i, "Tiket akan ditutup dan dihapus dalam 5 detik... ", false)

	channelID := i.ChannelID
	go func() {
		time.Sleep(5 * time.Second)
		if _, err := s.ChannelDelete(channelID); err != nil {
			log.Printf("gagal hapus tiket: %v", err)
			return
		}
		if err := ctx.Tickets.Remove(channelID); err != nil {
			log.Printf("gagal menghapus catatan aktivitas tiket %s: %v", channelID, err)
		}
	}()
}

func ticketButtonComponents() []discordgo.MessageComponent {
	return []discordgo.MessageComponent{
		discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{
				discordgo.Button{Label: "Buat Tiket Bantuan", Style: discordgo.SuccessButton, Emoji: &discordgo.ComponentEmoji{Name: "🎫"}, CustomID: "tiket_bantuan"},
			},
		},
	}
}

func closeTicketButtonComponents() []discordgo.MessageComponent {
	return []discordgo.MessageComponent{
		discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{
				discordgo.Button{Label: "Tutup Tiket", Style: discordgo.DangerButton, Emoji: &discordgo.ComponentEmoji{Name: "🔒"}, CustomID: "tutup_tiket"},
			},
		},
	}
}
