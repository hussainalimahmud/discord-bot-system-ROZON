package commands

import (
	"fmt"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
)

func HandleAdminPoin(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate) {
	if !RequireAdminBesarOnly(s, i) {
		return
	}
	aksi := OptionStringValue(OptionByName(i.ApplicationCommandData().Options, "aksi"))
	switch aksi {
	case "beri":
		handleMultiPoints(ctx, s, i, i.ApplicationCommandData().Options, true)
	case "kurangi":
		handleMultiPoints(ctx, s, i, i.ApplicationCommandData().Options, false)
	}
}

func handleMultiPoints(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption, isGive bool) {
	RespondDeferredEphemeral(s, i)

	memberNames := []string{"member", "member_2", "member_3", "member_4", "member_5", "member_6", "member_7", "member_8", "member_9", "member_10"}
	memberIDs := CollectOptionIDs(options, memberNames)
	jumlahOpt := OptionByName(options, "jumlah")
	if len(memberIDs) == 0 || jumlahOpt == nil {
		EditDeferredResponse(s, i, "❌ Data member atau jumlah poin nggak valid.")
		return
	}

	jumlah := jumlahOpt.IntValue()
	if jumlah < 0 {
		jumlah = -jumlah
	}
	delta := jumlah
	if !isGive {
		delta = -jumlah
	}

	var success, failed, botRejected []string
	for _, mID := range memberIDs {
		member, err := s.GuildMember(i.GuildID, mID)
		if err != nil {
			failed = append(failed, fmt.Sprintf("<@%s> (Member tidak ditemukan)", mID))
			continue
		}
		if IsBotTarget(member) {
			botRejected = append(botRejected, fmt.Sprintf("<@%s>", mID))
			continue
		}

		newPoints, err := ctx.Points.AddPoints(mID, delta)
		if err != nil {
			failed = append(failed, fmt.Sprintf("<@%s> (Gagal update DB)", mID))
			continue
		}
		if err := ctx.Roles.SyncKarmaRole(s, i.GuildID, mID, newPoints); err != nil {
			log.Printf("gagal update karma role setelah admin_poin: %v", err)
		}
		success = append(success, fmt.Sprintf("<@%s> (Poin: %d)", mID, newPoints))
	}

	var sb strings.Builder
	if len(success) > 0 {
		if isGive {
			sb.WriteString(fmt.Sprintf("✅ **Berhasil menambahkan %d poin:** %s\n", jumlah, strings.Join(success, ", ")))
		} else {
			sb.WriteString(fmt.Sprintf("✅ **Berhasil mengurangi %d poin:** %s\n", jumlah, strings.Join(success, ", ")))
		}
	}
	if len(failed) > 0 {
		sb.WriteString(fmt.Sprintf("❌ **Gagal:** %s\n", strings.Join(failed, ", ")))
	}
	if len(botRejected) > 0 {
		sb.WriteString(fmt.Sprintf("🤖 **Ditolak (Target adalah Bot / Bot Member):** %s\n", strings.Join(botRejected, ", ")))
	}
	EditDeferredResponse(s, i, sb.String())
}
