package commands

import (
	"fmt"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"rozon-go-bot/internal/config"
	"rozon-go-bot/internal/services"
)

func HandleAdminRole(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate) {
	if !RequireAdminBesarOnly(s, i) {
		return
	}
	aksi := OptionStringValue(OptionByName(i.ApplicationCommandData().Options, "aksi"))
	switch aksi {
	case "tambah":
		handleMultiRoleAction(ctx, s, i, i.ApplicationCommandData().Options, true)
	case "cabut":
		handleMultiRoleAction(ctx, s, i, i.ApplicationCommandData().Options, false)
	case "lihat":
		handleListMemberRoles(s, i, i.ApplicationCommandData().Options)
	}
}

func handleMultiRoleAction(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption, isAdd bool) {
	RespondDeferredEphemeral(s, i)

	memberNames := []string{"member", "member_2", "member_3", "member_4", "member_5", "member_6", "member_7", "member_8", "member_9", "member_10"}
	roleNames := []string{"role_1", "role_2", "role_3", "role_4", "role_5", "role_6", "role_7", "role_8", "role_9", "role_10"}

	memberIDs := CollectOptionIDs(options, memberNames)
	roleIDs := CollectOptionIDs(options, roleNames)

	if len(memberIDs) == 0 || len(roleIDs) == 0 {
		EditDeferredResponse(s, i, "❌ Pilih minimal 1 member dan 1 role.")
		return
	}

	var filteredRoles, protectedRoles, protectedCriminalRoles []string
	for _, rID := range roleIDs {
		if rID == config.MagangRoleID {
			protectedRoles = append(protectedRoles, fmt.Sprintf("<@&%s>", rID))
			continue
		}
		if rID == config.CriminalRoleID {
			protectedCriminalRoles = append(protectedCriminalRoles, fmt.Sprintf("<@&%s>", rID))
			continue
		}
		filteredRoles = append(filteredRoles, rID)
	}

	var successPairs, skippedPairs, failedPairs, botRejected []string
	for _, mID := range memberIDs {
		member, err := s.GuildMember(i.GuildID, mID)
		if err != nil {
			for _, rID := range filteredRoles {
				failedPairs = append(failedPairs, fmt.Sprintf("<@&%s> → <@%s>", rID, mID))
			}
			continue
		}
		if IsBotTarget(member) {
			botRejected = append(botRejected, fmt.Sprintf("<@%s>", mID))
			continue
		}

		for _, rID := range filteredRoles {
			hasRole := services.ContainsString(member.Roles, rID)
			isVIPRole := rID == config.BoosterRoleID
			if isAdd {
				if isVIPRole && services.ContainsString(member.Roles, config.CriminalRoleID) {
					if ctx != nil && ctx.VIPRepo != nil && i.Member != nil && i.Member.User != nil {
						_ = ctx.VIPRepo.Add(mID, i.Member.User.ID, time.Now().Unix())
					}
					skippedPairs = append(skippedPairs, fmt.Sprintf("<@&%s> → <@%s> (dicatat VIP permanen, dipasang setelah bebas penjara)", rID, mID))
					continue
				}
				if hasRole {
					if isVIPRole && ctx != nil && ctx.VIPRepo != nil && i.Member != nil && i.Member.User != nil {
						_ = ctx.VIPRepo.Add(mID, i.Member.User.ID, time.Now().Unix())
						successPairs = append(successPairs, fmt.Sprintf("<@&%s> → <@%s> (dipermanenkan)", rID, mID))
					} else {
						skippedPairs = append(skippedPairs, fmt.Sprintf("<@&%s> → <@%s>", rID, mID))
					}
					continue
				}
				if services.ContainsString(config.RoleKenaikanIDs, rID) {
					for _, kenaikanID := range config.RoleKenaikanIDs {
						if kenaikanID != rID && services.ContainsString(member.Roles, kenaikanID) {
							_ = s.GuildMemberRoleRemove(i.GuildID, mID, kenaikanID)
						}
					}
				} else if services.ContainsString(config.RoleStaffIDs, rID) {
					for _, staffID := range config.RoleStaffIDs {
						if staffID != rID && services.ContainsString(member.Roles, staffID) {
							_ = s.GuildMemberRoleRemove(i.GuildID, mID, staffID)
						}
					}
				}
				if err := s.GuildMemberRoleAdd(i.GuildID, mID, rID); err != nil {
					failedPairs = append(failedPairs, fmt.Sprintf("<@&%s> → <@%s>", rID, mID))
				} else {
					if isVIPRole && ctx != nil && ctx.VIPRepo != nil && i.Member != nil && i.Member.User != nil {
						_ = ctx.VIPRepo.Add(mID, i.Member.User.ID, time.Now().Unix())
						if ctx.AntiSpam != nil {
							ctx.AntiSpam.RecordVIPChange(true)
						}
					}
					successPairs = append(successPairs, fmt.Sprintf("<@&%s> → <@%s>", rID, mID))
				}
			} else {
				if isVIPRole && ctx != nil && ctx.VIPRepo != nil {
					_ = ctx.VIPRepo.Remove(mID)
				}
				if !hasRole {
					skippedPairs = append(skippedPairs, fmt.Sprintf("<@&%s> → <@%s>", rID, mID))
					continue
				}
				if err := s.GuildMemberRoleRemove(i.GuildID, mID, rID); err != nil {
					failedPairs = append(failedPairs, fmt.Sprintf("<@&%s> → <@%s>", rID, mID))
				} else {
					if isVIPRole && ctx != nil && ctx.AntiSpam != nil {
						ctx.AntiSpam.RecordVIPChange(false)
					}
					successPairs = append(successPairs, fmt.Sprintf("<@&%s> → <@%s>", rID, mID))
				}
			}
		}
	}

	actionLabel := "memberikan"
	if !isAdd {
		actionLabel = "mencabut"
	}

	var sections []string
	if len(successPairs) > 0 {
		sections = append(sections, fmt.Sprintf("**✅ Berhasil %s role:**\n%s", actionLabel, strings.Join(successPairs, "\n")))
	}
	if len(skippedPairs) > 0 {
		sections = append(sections, fmt.Sprintf("**⏭️ Dilewati:**\n%s", strings.Join(skippedPairs, "\n")))
	}
	if len(failedPairs) > 0 {
		sections = append(sections, fmt.Sprintf("**❌ Gagal %s role:**\n%s", actionLabel, strings.Join(failedPairs, "\n")))
	}
	if len(protectedRoles) > 0 {
		sections = append(sections, fmt.Sprintf("**🔒 Dilewati (Role Akses Bot hanya via `/akses_bot`):**\n%s", strings.Join(protectedRoles, ", ")))
	}
	if len(protectedCriminalRoles) > 0 {
		sections = append(sections, fmt.Sprintf("**⛓️ Dilewati (Role Penjara/Kriminal hanya via `/penjara`):**\n%s", strings.Join(protectedCriminalRoles, ", ")))
	}
	if len(botRejected) > 0 {
		sections = append(sections, fmt.Sprintf("**🤖 Ditolak (Target adalah Bot / Bot Member):**\n%s", strings.Join(botRejected, ", ")))
	}

	if len(sections) == 0 {
		EditDeferredResponse(s, i, "Tidak ada perubahan role yang dilakukan.")
		return
	}

	embed := &discordgo.MessageEmbed{
		Description: strings.Join(sections, "\n────────────────────────\n"),
		Color:       0x3498DB,
	}
	_, _ = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	})
}

func handleListMemberRoles(s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption) {
	memberNames := []string{"member", "member_2", "member_3", "member_4", "member_5", "member_6", "member_7", "member_8", "member_9", "member_10"}
	memberIDs := CollectOptionIDs(options, memberNames)
	if len(memberIDs) == 0 {
		RespondEphemeral(s, i, "❌ Pilih member-nya dulu, Zon!")
		return
	}

	if len(memberIDs) == 1 {
		memberID := memberIDs[0]
		member, err := s.GuildMember(i.GuildID, memberID)
		if err != nil {
			RespondEphemeral(s, i, "❌ Gagal ngambil data member. Mungkin dia udah left?")
			return
		}
		if len(member.Roles) == 0 {
			RespondEphemeral(s, i, fmt.Sprintf("Member <@%s> nggak punya role apa-apa selain @everyone.", memberID))
			return
		}
		var roleList []string
		for _, roleID := range member.Roles {
			roleList = append(roleList, fmt.Sprintf("<@&%s>", roleID))
		}
		embed := &discordgo.MessageEmbed{
			Title:       fmt.Sprintf("🎭 Daftar Role: %s", DisplayNameFromMember(member)),
			Description: strings.Join(roleList, "\n"),
			Color:       0x3498DB,
			Thumbnail:   &discordgo.MessageEmbedThumbnail{URL: member.User.AvatarURL("128")},
			Footer:      &discordgo.MessageEmbedFooter{Text: fmt.Sprintf("Total: %d Role", len(member.Roles))},
		}
		RespondWithEmbed(s, i, embed, true)
		return
	}

	embed := &discordgo.MessageEmbed{Title: "🎭 Daftar Role Member", Color: 0x3498DB}
	for _, memberID := range memberIDs {
		member, err := s.GuildMember(i.GuildID, memberID)
		if err != nil {
			embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: memberID, Value: "❌ Member tidak ditemukan", Inline: false})
			continue
		}
		if len(member.Roles) == 0 {
			embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: DisplayNameFromMember(member), Value: "Tidak punya role selain @everyone", Inline: false})
			continue
		}
		var roleList []string
		for _, roleID := range member.Roles {
			roleList = append(roleList, fmt.Sprintf("<@&%s>", roleID))
		}
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
			Name:   fmt.Sprintf("%s (%d Role)", DisplayNameFromMember(member), len(member.Roles)),
			Value:  strings.Join(roleList, ", "),
			Inline: false,
		})
	}
	RespondWithEmbed(s, i, embed, true)
}
