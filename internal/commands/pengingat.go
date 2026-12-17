package commands

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

func HandlePengingat(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate) {
	aksi := OptionStringValue(OptionByName(i.ApplicationCommandData().Options, "aksi"))
	switch aksi {
	case "tambah":
		RespondDeferredEphemeral(s, i)
		if !HasAdminAccess(s, i) {
			EditDeferredResponse(s, i, "❌ DITOLAK! Kamu bukan Admin Besar atau Admin Magang. Nggak boleh nyentuh tombol ini!")
			return
		}
		go LogMagangAction(s, i, "/pengingat tambah")
		tambahPengingat(ctx, s, i, i.ApplicationCommandData().Options)
	case "list":
		listPengingat(ctx, s, i, i.ApplicationCommandData().Options)
	case "hapus":
		RespondDeferredEphemeral(s, i)
		if !HasAdminAccess(s, i) {
			EditDeferredResponse(s, i, "❌ DITOLAK! Kamu bukan Admin Besar atau Admin Magang. Nggak boleh nyentuh tombol ini!")
			return
		}
		go LogMagangAction(s, i, "/pengingat hapus")
		hapusPengingat(ctx, s, i, i.ApplicationCommandData().Options)
	}
}

func tambahPengingat(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption) {
	tugas := OptionStringValue(OptionByName(options, "tugas"))
	waktuStr := OptionStringValue(OptionByName(options, "waktu"))
	if tugas == "" || waktuStr == "" {
		EditDeferredResponse(s, i, "❌ Nama tugas dan waktunya harus diisi!")
		return
	}

	tampilan := OptionStringValue(OptionByName(options, "tampilkan"))
	isPublic := tampilan == "publik"

	loc, errLoc := time.LoadLocation("Asia/Jakarta")
	if errLoc != nil {
		loc = time.Local
	}
	waktu, err := time.ParseInLocation("02-01-2006 15:04", waktuStr, loc)
	if err != nil {
		EditDeferredResponse(s, i, "❌ Format waktu salah! Gunakan: `DD-MM-YYYY HH:MM`")
		return
	}
	if waktu.Before(time.Now()) {
		EditDeferredResponse(s, i, fmt.Sprintf("❌ Waktunya udah lewat, %s! Ngapain ditambah?", DisplayNameFromInteraction(i)))
		return
	}

	if err := ctx.Reminders.Add(i.Member.User.ID, i.ChannelID, tugas, waktu, isPublic); err != nil {
		EditDeferredResponse(s, i, "❌ Gagal menyimpan ke database.")
		return
	}

	tipe := "Privat"
	if isPublic {
		tipe = "Publik"
	}
	EditDeferredResponse(s, i, fmt.Sprintf("✅ Mantap! Pengingat **%s** berhasil disimpan untuk %s.\nMode: %s", tugas, waktu.Format("02 January 2006 15:04"), tipe))
}

func listPengingat(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption) {
	tampilan := OptionStringValue(OptionByName(options, "tampilkan"))
	ephemeral := true
	isAdmin := HasAdminAccess(s, i)

	if tampilan == "publik" && isAdmin {
		ephemeral = false
		go LogMagangAction(s, i, "/pengingat list (Publik)")
	}

	flags := discordgo.MessageFlags(0)
	if ephemeral {
		flags = discordgo.MessageFlagsEphemeral
	}

	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: flags},
	})

	reminders, err := ctx.Reminders.ListAll()
	if err != nil {
		EditDeferredResponse(s, i, "❌ Gagal menarik data jadwal dari database.")
		return
	}

	embed := &discordgo.MessageEmbed{Title: "📅 Daftar Deadline & Jadwal", Color: 0x3498DB}
	count := 0
	indexDinamis := 1
	for _, r := range reminders {
		if !isAdmin && !r.IsPublic {
			continue
		}
		count++
		tipe := "🎫 Privat"
		if r.IsPublic {
			tipe = "📢 Publik"
		}
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
			Name:   fmt.Sprintf("ID: %d - %s", indexDinamis, r.Task),
			Value:  fmt.Sprintf("⏰ %s | %s", r.Time.Format("02 January 2006 15:04"), tipe),
			Inline: false,
		})
		indexDinamis++
	}

	if count == 0 {
		msg := "Belum ada jadwal publik nih. Santai dulu Choy!"
		if isAdmin {
			msg = "Belum ada jadwal atau tenggat waktu sama sekali di database."
		}
		EditDeferredResponse(s, i, msg)
		return
	}

	_, _ = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Embeds: &[]*discordgo.MessageEmbed{embed}})
}

func hapusPengingat(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption) {
	rawID := strings.TrimSpace(OptionStringValue(OptionByName(options, "id")))
	if rawID == "" {
		EditDeferredResponse(s, i, "❌ ID pengingat belum diisi! Cek ID-nya pakai opsi list dulu ya.")
		return
	}

	parts := strings.Split(rawID, ",")
	if len(parts) > 5 {
		EditDeferredResponse(s, i, "❌ Maksimal hanya bisa menghapus **5** pengingat sekaligus!")
		return
	}

	var targetIndices []int
	seen := make(map[int]struct{})
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed == "" {
			continue
		}
		num, err := strconv.Atoi(trimmed)
		if err != nil || num <= 0 {
			EditDeferredResponse(s, i, fmt.Sprintf("❌ ID `%s` tidak valid! Masukkan angka seperti `1` atau `1,2,3`.", trimmed))
			return
		}
		if _, ok := seen[num]; !ok {
			seen[num] = struct{}{}
			targetIndices = append(targetIndices, num-1)
		}
	}

	if len(targetIndices) == 0 {
		EditDeferredResponse(s, i, "❌ Tidak ada ID valid yang dimasukkan.")
		return
	}

	allRows, err := ctx.Reminders.ListAll()
	if err != nil {
		EditDeferredResponse(s, i, "❌ Gagal membaca daftar pengingat.")
		return
	}

	var deletedMsgs, notFoundMsgs []string
	for _, idx := range targetIndices {
		if idx < 0 || idx >= len(allRows) {
			notFoundMsgs = append(notFoundMsgs, fmt.Sprintf("%d", idx+1))
			continue
		}
		target := allRows[idx]
		if err := ctx.Reminders.DeleteByID(target.ID); err != nil {
			notFoundMsgs = append(notFoundMsgs, fmt.Sprintf("%d (error DB)", idx+1))
			continue
		}
		deletedMsgs = append(deletedMsgs, fmt.Sprintf("• **%s** (ID: %d - %s)", target.Task, idx+1, target.Time.Format("02 January 2006 15:04")))
	}

	var sb strings.Builder
	if len(deletedMsgs) > 0 {
		sb.WriteString(fmt.Sprintf("✅ **Berhasil menghapus pengingat:**\n%s\n", strings.Join(deletedMsgs, "\n")))
	}
	if len(notFoundMsgs) > 0 {
		sb.WriteString(fmt.Sprintf("❌ **ID tidak ditemukan:** %s\n", strings.Join(notFoundMsgs, ", ")))
	}
	if sb.Len() == 0 {
		sb.WriteString("❌ Tidak ada pengingat yang dihapus.")
	}
	EditDeferredResponse(s, i, sb.String())
}
