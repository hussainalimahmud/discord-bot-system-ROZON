package commands

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/bwmarrin/discordgo"

	"rozon-go-bot/internal/config"
	"rozon-go-bot/internal/repositories"
	"rozon-go-bot/internal/services"
)

type Context struct {
	Points       *services.PointService
	Roles        *services.RoleService
	Reminders    *services.ReminderService
	Tickets      *services.TicketService
	AntiSpam     *services.AntiSpamService
	Guard        *services.GuardService
	PrisonerRepo *repositories.PrisonerRepository
	UpdateRepo   *repositories.UpdateRepository
	VIPRepo      *repositories.VIPRepository
}

func HasRoleID(member *discordgo.Member, roleID string) bool {
	if member == nil || roleID == "" {
		return false
	}
	for _, r := range member.Roles {
		if r == roleID {
			return true
		}
	}
	return false
}

func IsAdminBesarMember(member *discordgo.Member) bool {
	return HasRoleID(member, config.AdminRoleID)
}

func HasAdminAccessMember(member *discordgo.Member) bool {
	return IsAdminBesarMember(member) || HasRoleID(member, config.MagangRoleID)
}

func IsBotTarget(member *discordgo.Member) bool {
	if member == nil {
		return false
	}
	if member.User != nil && member.User.Bot {
		return true
	}
	return HasRoleID(member, config.BotMemberRoleID)
}

func HasAdminAccess(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	if i.Member == nil || i.Member.User == nil {
		return false
	}
	if HasAdminAccessMember(i.Member) {
		return true
	}
	if member, err := s.GuildMember(i.GuildID, i.Member.User.ID); err == nil {
		return HasAdminAccessMember(member)
	}
	return false
}

func RequireAdminBesarOnly(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	if i.Member == nil || i.Member.User == nil {
		RespondEphemeral(s, i, "❌ Waduh Chuy, data member-nya nggak kebaca!")
		return false
	}
	if !IsAdminBesarMember(i.Member) {
		RespondEphemeral(s, i, "❌ DITOLAK! Perintah ini SANGAT RAHASIA dan cuma bisa diakses sama **『 👑 』ADMIN BESAR** asli!")
		return false
	}
	return true
}

func RequireAdminOrAccess(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	if !HasAdminAccess(s, i) {
		RespondEphemeral(s, i, "❌ DITOLAK! Kamu bukan Admin Besar atau Admin Magang. Nggak boleh nyentuh tombol ini!")
		return false
	}
	return true
}

func LogMagangAction(s *discordgo.Session, i *discordgo.InteractionCreate, actionName string) {
	if i.Member == nil || i.Member.User == nil || IsAdminBesarMember(i.Member) {
		return
	}

	embed := &discordgo.MessageEmbed{
		Title: "🕵️‍♂️ Log Aktivitas Admin Magang",
		Color: 0x9B59B6,
		Fields: []*discordgo.MessageEmbedField{
			{Name: "Pelaku", Value: fmt.Sprintf("<@%s>", i.Member.User.ID), Inline: true},
			{Name: "Channel", Value: fmt.Sprintf("<#%s>", i.ChannelID), Inline: true},
			{Name: "Aktivitas", Value: fmt.Sprintf("Menggunakan command: `%s`", actionName), Inline: false},
		},
		Timestamp: time.Now().Format(time.RFC3339),
	}

	_, _ = s.ChannelMessageSendEmbed(config.ChannelLogAdmin, embed)
}

func GetRulesEmbed() *discordgo.MessageEmbed {
	garisPembatas := "\n──────────────────────────────────────\n\u200b"

	return &discordgo.MessageEmbed{
		Title:       "📜 PERATURAN RESMI SERVER GACOR",
		Description: "-# ⏱️ Member dapat memanggil aturan ini maksimal 1 kali setiap 1 menit.\nHarap dibaca dan dipatuhi demi kenyamanan kita bersama di tongkrongan ini!" + garisPembatas,
		Color:       0xF1C40F,
		Fields: []*discordgo.MessageEmbedField{
			{
				Name: "📃 Aturan Utama (General Rules)\n",
				Value: "• **Hormati Sesama Member:**\n" +
					"Dilarang keras melakukan perundungan (*bullying*), pelecehan, atau ancaman kepada member lain. Gunakan bahasa yang sopan dan hargai opini orang lain.\n\n" +
					"• **Dilarang Membahas SARA & Politik:**\n" +
					"Jauhkan server ini dari perdebatan sensitif terkait Suku, Agama, Ras, dan Antargolongan, serta politik praktis yang berpotensi memicu keributan.\n\n" +
					"• **Dilarang Keras Mengirim Konten NSFW:**\n" +
					"Jangan mengirimkan gambar, video, atau tautan yang mengandung unsur pornografi, kekerasan ekstrem (*gore*), atau konten dewasa lainnya." + garisPembatas,
				Inline: false,
			},
			{
				Name: "💬 Aturan Chat & Teks\n",
				Value: "• **No Spamming:**\n" +
					"Dilarang mengirim pesan yang sama berulang-ulang, *flood text*, atau *spam mention* (seperti asal tag @everyone atau @here tanpa alasan).\n\n" +
					"• **Dilarang Promosi Sembarangan (Self-Promo):**\n" +
					"Jangan mempromosikan server Discord lain, jualan, atau link pribadi di sembarang channel. Gunakan channel khusus promosi jika sudah disediakan." + garisPembatas,
				Inline: false,
			},
			{
				Name: "🔈 Aturan Voice Channel & Mabar\n",
				Value: "• **Jaga Etika Mic (No Mic Spam):**\n" +
					"Dilarang spam soundboard serta berteriak-teriak tidak jelas. Gunakan fitur *Push to Talk* jika background ruangan kamu sedang sangat berisik.\n\n" +
					"• **Dilarang Toxic Berlebihan:**\n" +
					"Emosi saat lagi push rank atau geregetan pas mabar itu wajar, tapi jangan sampai melontarkan makian kasar yang menyerang personal ke sesama member." + garisPembatas,
				Inline: false,
			},
		},
		Footer: &discordgo.MessageEmbedFooter{
			Text: "Server GaCor - Main Bersih, Nongkrong Asik!",
		},
	}
}

func CollectOptionIDs(options []*discordgo.ApplicationCommandInteractionDataOption, names []string) []string {
	seen := make(map[string]struct{})
	var ids []string
	for _, name := range names {
		id := OptionIDValue(OptionByName(options, name))
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids
}

func DisplayNameFromInteraction(i *discordgo.InteractionCreate) string {
	if i.Member != nil {
		return DisplayNameFromMember(i.Member)
	}
	if i.User != nil {
		if i.User.GlobalName != "" {
			return i.User.GlobalName
		}
		return i.User.Username
	}
	return "member"
}

func DisplayNameFromMember(member *discordgo.Member) string {
	if member == nil {
		return "Member"
	}
	if member.Nick != "" {
		return member.Nick
	}
	if member.User != nil {
		if member.User.GlobalName != "" {
			return member.User.GlobalName
		}
		if member.User.Username != "" {
			return member.User.Username
		}
	}
	return "Member"
}

func IsForbidden(err error) bool {
	var restErr *discordgo.RESTError
	if errors.As(err, &restErr) && restErr.Message != nil {
		return restErr.Message.Code == discordgo.ErrCodeMissingPermissions
	}
	return false
}

func OptionByName(options []*discordgo.ApplicationCommandInteractionDataOption, name string) *discordgo.ApplicationCommandInteractionDataOption {
	for _, option := range options {
		if option.Name == name {
			return option
		}
	}
	return nil
}

func OptionIDValue(option *discordgo.ApplicationCommandInteractionDataOption) string {
	if option == nil {
		return ""
	}
	switch value := option.Value.(type) {
	case string:
		return value
	case float64:
		return strconv.FormatInt(int64(value), 10)
	default:
		return fmt.Sprint(value)
	}
}

func OptionStringValue(option *discordgo.ApplicationCommandInteractionDataOption) string {
	if option == nil {
		return ""
	}
	return option.StringValue()
}

func Respond(s *discordgo.Session, i *discordgo.InteractionCreate, content string, ephemeral bool) {
	flags := discordgo.MessageFlags(0)
	if ephemeral {
		flags = discordgo.MessageFlagsEphemeral
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Content: content, Flags: flags},
	}); err != nil {
		log.Printf("gagal merespons interaction: %v", err)
	}
}

func RespondDeferred(s *discordgo.Session, i *discordgo.InteractionCreate) {
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	})
}

func RespondDeferredEphemeral(s *discordgo.Session, i *discordgo.InteractionCreate) {
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	})
}

func EditDeferredResponse(s *discordgo.Session, i *discordgo.InteractionCreate, content string) {
	_, _ = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Content: &content})
}

func RespondEphemeral(s *discordgo.Session, i *discordgo.InteractionCreate, content string) {
	Respond(s, i, content, true)
}

func RespondWithEmbed(s *discordgo.Session, i *discordgo.InteractionCreate, embed *discordgo.MessageEmbed, ephemeral bool) {
	flags := discordgo.MessageFlags(0)
	if ephemeral {
		flags = discordgo.MessageFlagsEphemeral
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Embeds: []*discordgo.MessageEmbed{embed},
			Flags:  flags,
		},
	}); err != nil {
		log.Printf("gagal merespons embed interaction: %v", err)
	}
}
