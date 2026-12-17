package commands

import (
	"fmt"
	"strings"

	"github.com/bwmarrin/discordgo"

	"rozon-go-bot/internal/config"
)

func HandleAksesBot(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if !RequireAdminBesarOnly(s, i) {
		return
	}
	aksi := OptionStringValue(OptionByName(i.ApplicationCommandData().Options, "aksi"))
	switch aksi {
	case "beri":
		handleGiveAccess(s, i, i.ApplicationCommandData().Options)
	case "cabut":
		handleRemoveAccess(s, i, i.ApplicationCommandData().Options)
	case "list":
		handleListAccess(s, i)
	}
}

func handleGiveAccess(s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption) {
	RespondDeferredEphemeral(s, i)

	memberNames := []string{"member_1", "member_2", "member_3", "member_4", "member_5", "member_6", "member_7", "member_8", "member_9", "member_10"}
	memberIDs := CollectOptionIDs(options, memberNames)
	if len(memberIDs) == 0 {
		EditDeferredResponse(s, i, "❌ Kamu harus milih member-nya dulu kalau mau ngasih akses!")
		return
	}

	var success, skipped, failed, botRejected []string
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
		if IsAdminBesarMember(member) {
			skipped = append(skipped, fmt.Sprintf("<@%s> (Sudah Admin Besar)", mID))
			continue
		}
		if HasRoleID(member, config.MagangRoleID) {
			skipped = append(skipped, fmt.Sprintf("<@%s> (Sudah punya role Akses Bot)", mID))
			continue
		}
		if err := s.GuildMemberRoleAdd(i.GuildID, mID, config.MagangRoleID); err != nil {
			failed = append(failed, fmt.Sprintf("<@%s>", mID))
		} else {
			success = append(success, fmt.Sprintf("<@%s>", mID))
		}
	}

	var sb strings.Builder
	if len(success) > 0 {
		sb.WriteString(fmt.Sprintf("✅ **Berhasil memberi role <@&%s>:** %s\n", config.MagangRoleID, strings.Join(success, ", ")))
	}
	if len(skipped) > 0 {
		sb.WriteString(fmt.Sprintf("⏭️ **Dilewati:** %s\n", strings.Join(skipped, ", ")))
	}
	if len(failed) > 0 {
		sb.WriteString(fmt.Sprintf("❌ **Gagal:** %s\n", strings.Join(failed, ", ")))
	}
	if len(botRejected) > 0 {
		sb.WriteString(fmt.Sprintf("🤖 **Ditolak (Target adalah Bot / Bot Member):** %s\n", strings.Join(botRejected, ", ")))
	}
	EditDeferredResponse(s, i, sb.String())
}

func handleRemoveAccess(s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption) {
	RespondDeferredEphemeral(s, i)

	memberNames := []string{"member_1", "member_2", "member_3", "member_4", "member_5", "member_6", "member_7", "member_8", "member_9", "member_10"}
	memberIDs := CollectOptionIDs(options, memberNames)
	if len(memberIDs) == 0 {
		EditDeferredResponse(s, i, "❌ Kamu harus milih member-nya dulu kalau mau nyabut akses!")
		return
	}

	var success, skipped, failed, botRejected []string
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
		if !HasRoleID(member, config.MagangRoleID) {
			skipped = append(skipped, fmt.Sprintf("<@%s> (Memang tidak punya role Akses Bot)", mID))
			continue
		}
		if err := s.GuildMemberRoleRemove(i.GuildID, mID, config.MagangRoleID); err != nil {
			failed = append(failed, fmt.Sprintf("<@%s>", mID))
		} else {
			success = append(success, fmt.Sprintf("<@%s>", mID))
		}
	}

	var sb strings.Builder
	if len(success) > 0 {
		sb.WriteString(fmt.Sprintf("✅ **Berhasil mencabut role <@&%s>:** %s\n", config.MagangRoleID, strings.Join(success, ", ")))
	}
	if len(skipped) > 0 {
		sb.WriteString(fmt.Sprintf("⏭️ **Dilewati:** %s\n", strings.Join(skipped, ", ")))
	}
	if len(failed) > 0 {
		sb.WriteString(fmt.Sprintf("❌ **Gagal:** %s\n", strings.Join(failed, ", ")))
	}
	if len(botRejected) > 0 {
		sb.WriteString(fmt.Sprintf("🤖 **Ditolak (Target adalah Bot / Bot Member):** %s\n", strings.Join(botRejected, ", ")))
	}
	EditDeferredResponse(s, i, sb.String())
}

func handleListAccess(s *discordgo.Session, i *discordgo.InteractionCreate) {
	RespondDeferredEphemeral(s, i)

	var members []string
	after := ""
	for {
		page, err := s.GuildMembers(i.GuildID, after, 1000)
		if err != nil {
			EditDeferredResponse(s, i, "❌ Gagal menarik data admin magang dari server.")
			return
		}
		for _, m := range page {
			if HasRoleID(m, config.MagangRoleID) {
				members = append(members, fmt.Sprintf("• <@%s>", m.User.ID))
			}
		}
		if len(page) < 1000 {
			break
		}
		after = page[len(page)-1].User.ID
	}

	if len(members) == 0 {
		EditDeferredResponse(s, i, "📋 **Daftar Admin Magang:**\nBelum ada anak magang saat ini.")
		return
	}
	EditDeferredResponse(s, i, fmt.Sprintf("📋 **Daftar Admin Magang saat ini:**\n%s", strings.Join(members, "\n")))
}
