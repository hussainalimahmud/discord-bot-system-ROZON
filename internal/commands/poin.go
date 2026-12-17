package commands

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
)

func HandlePoin(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate) {
	aksi := OptionStringValue(OptionByName(i.ApplicationCommandData().Options, "aksi"))
	switch aksi {
	case "cek":
		handleCheckPoints(ctx, s, i)
	case "top":
		handleTopPoints(ctx, s, i)
	}
}

func handleCheckPoints(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Member == nil || i.Member.User == nil {
		RespondEphemeral(s, i, "❌ Data member tidak ditemukan.")
		return
	}
	msgCount, points, err := ctx.Points.GetStats(i.Member.User.ID)
	if err != nil {
		RespondEphemeral(s, i, "❌ Yah, data poinnya gagal dibaca.")
		return
	}
	RespondEphemeral(s, i, fmt.Sprintf("Wih, kamu sudah chat sebanyak %d kali di server ini dan total poinmu ada %d!", msgCount, points))
}

func handleTopPoints(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate) {
	tampilan := OptionStringValue(OptionByName(i.ApplicationCommandData().Options, "tampilkan"))
	ephemeral := true
	var warningMsg string

	if tampilan == "publik" {
		if HasAdminAccess(s, i) {
			ephemeral = false
			go LogMagangAction(s, i, "/poin top (Publik)")
		} else {
			warningMsg = "❌ *Eits! Cuma Admin yang bisa pamer top poin ke publik. Punya kamu aku bikin Privat ya!*\n\n"
		}
	}

	flags := discordgo.MessageFlags(0)
	if ephemeral {
		flags = discordgo.MessageFlagsEphemeral
	}

	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: flags},
	})

	entries, err := ctx.Points.ListLeaderboard()
	if err != nil {
		EditDeferredResponse(s, i, warningMsg+"Belum ada data poin nih")
		return
	}

	embed := &discordgo.MessageEmbed{Title: "🏆 Papan Peringkat Poin GaCor", Color: 0xF1C40F}
	rank := 1
	for _, entry := range entries {
		if rank > 10 {
			break
		}
		member, err := s.GuildMember(i.GuildID, entry.UserID)
		if err != nil {
			embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
				Name:   fmt.Sprintf("Rank %d. Mantan Member", rank),
				Value:  fmt.Sprintf("🪙 Poin: %d | 💬 Chat: %d", entry.Points, entry.MsgCount),
				Inline: false,
			})
			rank++
			continue
		}
		if IsBotTarget(member) {
			continue
		}
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
			Name:   fmt.Sprintf("Rank %d. %s", rank, DisplayNameFromMember(member)),
			Value:  fmt.Sprintf("🪙 Poin: %d | 💬 Chat: %d", entry.Points, entry.MsgCount),
			Inline: false,
		})
		rank++
	}

	if rank == 1 {
		EditDeferredResponse(s, i, warningMsg+"Belum ada member manusia yang ngumpulin poin nih!")
		return
	}

	if warningMsg != "" {
		_, _ = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Content: &warningMsg, Embeds: &[]*discordgo.MessageEmbed{embed}})
	} else {
		_, _ = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Embeds: &[]*discordgo.MessageEmbed{embed}})
	}
}
