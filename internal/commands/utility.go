package commands

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"rozon-go-bot/internal/config"
	"rozon-go-bot/internal/services"
)

func HandleInfoBot(s *discordgo.Session, i *discordgo.InteractionCreate) {
	tampilan := OptionStringValue(OptionByName(i.ApplicationCommandData().Options, "tampilkan"))
	ephemeral := true
	var warningMsg string

	if tampilan == "publik" {
		if HasAdminAccess(s, i) {
			ephemeral = false
			go LogMagangAction(s, i, "/info_bot (Publik)")
		} else {
			warningMsg = "❌ *Eits! Cuma Admin Besar & Admin Magang yang bisa menampilkan info bot ke publik. Punya kamu aku bikin Privat ya!*\n\n"
		}
	}

	embed := &discordgo.MessageEmbed{
		Title:       "(BOT ADMIN) ROZON",
		URL:         "https://chat.whatsapp.com/BNgNMOYgE2gJSpWV8C4fqv",
		Description: "Saya bot yang diutus untuk sedikit mengelola server ini",
		Color:       0x992D22,
		Fields: []*discordgo.MessageEmbedField{
			{Name: "Fitur", Value: "Gunakan `/` untuk menggunakan beberapa fitur yang ada.", Inline: false},
			{
				Name: "💬 Perintah Member",
				Value: "- `/poin` : Cek poin & lihat peringkat member\n" +
					"- `/info_bot` : Info lengkap panduan & fitur bot\n" +
					"- `/pengingat` : Lihat jadwal atau deadline tugas (Privat)\n" +
					"- `/undian` : Acak urutan peserta undian",
				Inline: false,
			},
			{
				Name: "👑 Admin Magang",
				Value: "- Semua perintah member di atas\n" +
					"- `/admin_chat` : Setup tiket, printer, & **Panggil/Usir Satpam Anti-Spam**\n" +
					"- `/pengingat` : Tambah, Hapus, dan nampilin jadwal secara publik\n" +
					"- `/bersihkan` : Sapu jagat hapus chat massal\n" +
					"- `/penjara` : Penjarakan member, bebaskan, & cek tahanan",
				Inline: false,
			},
			{
				Name: "🏆 Admin Besar Only",
				Value: "- Semua perintah di atas\n" +
					"- `/admin_poin` : Kasih atau kurangi poin member (Akses Penuh)\n" +
					"- `/akses_bot` : Kasih hak admin magang ke member lain\n" +
					"- `/admin_role` : Kasih atau cabut role manual dari member\n" +
					"- `/hapus_channel` : Hapus channel mana pun yang kamu mau",
				Inline: false,
			},
			{
				Name:   "Feedback",
				Value:  "Jika kamu memiliki feedback atau saran, silakan kirimkan melalui tiket bantuan.",
				Inline: false,
			},
		},
		Footer: &discordgo.MessageEmbedFooter{Text: "Have a Good Day, Sleeping Well!"},
	}

	if i.Member != nil && i.Member.User != nil {
		embed.Author = &discordgo.MessageEmbedAuthor{
			Name:    i.Member.User.Username,
			IconURL: i.Member.User.AvatarURL(""),
		}
	}

	flags := discordgo.MessageFlags(0)
	if ephemeral {
		flags = discordgo.MessageFlagsEphemeral
	}

	logoPath := filepath.Join(config.AssetsDir, config.LogoFileName)
	file, err := os.Open(logoPath)
	if err != nil {
		file, err = os.Open(filepath.Join(".", config.LogoFileName))
	}
	if err == nil {
		defer file.Close()
		embed.Thumbnail = &discordgo.MessageEmbedThumbnail{URL: "attachment://" + config.LogoFileName}
		err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: warningMsg,
				Embeds:  []*discordgo.MessageEmbed{embed},
				Flags:   flags,
				Files:   []*discordgo.File{{Name: config.LogoFileName, Reader: file}},
			},
		})
		if err == nil {
			return
		}
		log.Printf("gagal kirim embed dengan logo, fallback tanpa file: %v", err)
	}

	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: warningMsg,
			Embeds:  []*discordgo.MessageEmbed{embed},
			Flags:   flags,
		},
	})
}

func HandleBersihkan(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if !RequireAdminOrAccess(s, i) {
		return
	}
	RespondDeferredEphemeral(s, i)

	mode := OptionStringValue(OptionByName(i.ApplicationCommandData().Options, "mode"))
	jumlahOpt := OptionByName(i.ApplicationCommandData().Options, "jumlah")
	if jumlahOpt == nil {
		return
	}
	jumlah := int(jumlahOpt.IntValue())
	if jumlah < 1 || jumlah > 100 {
		EditDeferredResponse(s, i, "❌ Jumlahnya harus antara 1 sampai 100 pesan aja Chuy!")
		return
	}

	var messages []*discordgo.Message
	var err error
	if mode == "terbaru" {
		messages, err = s.ChannelMessages(i.ChannelID, jumlah, "", "", "")
	} else {
		messages, err = s.ChannelMessages(i.ChannelID, jumlah, "", "1", "")
	}
	if err != nil || len(messages) == 0 {
		EditDeferredResponse(s, i, "❌ Gagal ngambil pesan atau emang udah kosong channelnya.")
		return
	}

	var bulkDeleteIDs, oldMessageIDs []string
	fourteenDaysAgo := time.Now().AddDate(0, 0, -14)
	for _, msg := range messages {
		if msg.Timestamp.Before(fourteenDaysAgo) {
			oldMessageIDs = append(oldMessageIDs, msg.ID)
		} else {
			bulkDeleteIDs = append(bulkDeleteIDs, msg.ID)
		}
	}

	if len(bulkDeleteIDs) > 0 {
		if err = s.ChannelMessagesBulkDelete(i.ChannelID, bulkDeleteIDs); err != nil {
			log.Printf("Gagal bulk delete: %v", err)
		}
	}
	for _, id := range oldMessageIDs {
		_ = s.ChannelMessageDelete(i.ChannelID, id)
		time.Sleep(50 * time.Millisecond)
	}

	go LogMagangAction(s, i, fmt.Sprintf("/bersihkan %s %d pesan", mode, jumlah))
	EditDeferredResponse(s, i, fmt.Sprintf("🧹 Cihuy! Berhasil menyapu bersih **%d** pesan (%s) dari channel ini!", len(messages), mode))
}

func HandleDeleteChannel(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate) {
	channelOptNames := []string{"channel_1", "channel_2", "channel_3", "channel_4", "channel_5", "channel_6", "channel_7", "channel_8", "channel_9", "channel_10"}
	targetChannels := CollectOptionIDs(i.ApplicationCommandData().Options, channelOptNames)
	if len(targetChannels) == 0 {
		targetChannels = []string{i.ChannelID}
	}

	token := fmt.Sprintf("%d_%d", time.Now().UnixNano(), rand.Intn(10000))
	ctx.AntiSpam.SavePendingDelete(token, services.PendingChannelDelete{
		AdminID:    i.Member.User.ID,
		ChannelIDs: targetChannels,
		CreatedAt:  time.Now(),
	})

	var mentions []string
	for _, chID := range targetChannels {
		mentions = append(mentions, fmt.Sprintf("• <#%s>", chID))
	}

	embed := &discordgo.MessageEmbed{
		Title:       "⚠️ Konfirmasi Hapus Channel",
		Description: fmt.Sprintf("Kamu yakin ingin menghapus **%d** channel berikut secara permanen?\n\n%s\n\n*Tindakan ini tidak dapat dibatalkan!*", len(targetChannels), strings.Join(mentions, "\n")),
		Color:       0xE74C3C,
	}

	components := []discordgo.MessageComponent{
		discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{
				discordgo.Button{Label: "🗑️ Hapus", Style: discordgo.DangerButton, CustomID: "hapus_ch:" + token},
				discordgo.Button{Label: "❌ Batal", Style: discordgo.SecondaryButton, CustomID: "batal_hapus_ch:" + token},
			},
		},
	}

	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Embeds:     []*discordgo.MessageEmbed{embed},
			Components: components,
			Flags:      discordgo.MessageFlagsEphemeral,
		},
	})
}

func HandleDeleteChannelConfirmButton(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate, token string) {
	pending, ok := ctx.AntiSpam.GetPendingDelete(token)
	if !ok {
		RespondEphemeral(s, i, "❌ Konfirmasi penghapusan ini sudah kedaluwarsa atau sudah diproses.")
		return
	}
	if i.Member == nil || i.Member.User == nil || pending.AdminID != i.Member.User.ID {
		RespondEphemeral(s, i, "❌ Hanya Admin yang menjalankan perintah ini yang boleh mengonfirmasi.")
		return
	}

	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseModal,
		Data: &discordgo.InteractionResponseData{
			CustomID: "modal_hapus_ch:" + token,
			Title:    "Konfirmasi Hapus Channel",
			Components: []discordgo.MessageComponent{
				discordgo.ActionsRow{
					Components: []discordgo.MessageComponent{
						discordgo.TextInput{
							CustomID:    "input_konfirmasi",
							Label:       "Ketik 'HAPUS' untuk konfirmasi:",
							Style:       discordgo.TextInputShort,
							Placeholder: "HAPUS",
							Required:    true,
							MinLength:   5,
							MaxLength:   5,
						},
					},
				},
			},
		},
	})
}

func HandleDeleteChannelCancelButton(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate, token string) {
	pending, ok := ctx.AntiSpam.PopPendingDelete(token)
	if ok && (i.Member == nil || i.Member.User == nil || pending.AdminID != i.Member.User.ID) {
		ctx.AntiSpam.SavePendingDelete(token, pending)
		RespondEphemeral(s, i, "❌ Hanya Admin yang menjalankan perintah ini yang boleh membatalkan.")
		return
	}

	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseUpdateMessage,
		Data: &discordgo.InteractionResponseData{
			Content:    "✅ Penghapusan channel telah dibatalkan. Semua channel aman!",
			Embeds:     []*discordgo.MessageEmbed{},
			Components: []discordgo.MessageComponent{},
		},
	})
}

func HandleDeleteChannelModal(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate, token string) {
	data := i.ModalSubmitData()
	var inputText string
	for _, rowComp := range data.Components {
		if row, ok := rowComp.(*discordgo.ActionsRow); ok {
			for _, inner := range row.Components {
				if textInput, ok := inner.(*discordgo.TextInput); ok && textInput.CustomID == "input_konfirmasi" {
					inputText = strings.TrimSpace(textInput.Value)
				}
			}
		}
	}

	if inputText != "HAPUS" {
		RespondEphemeral(s, i, fmt.Sprintf("❌ Teks konfirmasi salah (kamu mengetik: `%s`). Harus mengetik persis: `HAPUS`. Penghapusan dibatalkan demi keamanan!", inputText))
		return
	}

	pending, ok := ctx.AntiSpam.PopPendingDelete(token)
	if !ok {
		RespondEphemeral(s, i, "❌ Sesi konfirmasi ini sudah kedaluwarsa atau sudah diproses.")
		return
	}
	if i.Member == nil || i.Member.User == nil || pending.AdminID != i.Member.User.ID {
		RespondEphemeral(s, i, "❌ Hanya Admin yang menjalankan perintah ini yang boleh mengonfirmasi.")
		return
	}

	var mentions []string
	for _, chID := range pending.ChannelIDs {
		mentions = append(mentions, fmt.Sprintf("<#%s>", chID))
	}
	RespondEphemeral(s, i, fmt.Sprintf("🚨 Konfirmasi kata sandi diterima! Channel berikut akan dihapus dalam 3 detik... Bye bye!\n%s", strings.Join(mentions, ", ")))

	go func(chIDs []string) {
		time.Sleep(3 * time.Second)
		for _, chID := range chIDs {
			if _, err := s.ChannelDelete(chID); err != nil && !IsForbidden(err) {
				log.Printf("gagal hapus channel %s: %v", chID, err)
			}
		}
	}(pending.ChannelIDs)
}
