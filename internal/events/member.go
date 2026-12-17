package events

import (
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"

	"rozon-go-bot/internal/config"
)

func (h *Handler) OnGuildMemberAdd(s *discordgo.Session, member *discordgo.GuildMemberAdd) {
	if member.User == nil || member.User.Bot {
		return
	}

	if err := h.CmdCtx.Points.EnsureUser(member.User.ID); err != nil {
		log.Printf("Gagal mendaftarkan member baru ke database: %v", err)
	}

	if jailed, err := h.CmdCtx.PrisonerRepo.Exists(member.User.ID); err == nil && jailed {
		jailRoles := []string{config.CriminalRoleID}
		if _, err := s.GuildMemberEdit(member.GuildID, member.User.ID, &discordgo.GuildMemberParams{Roles: &jailRoles}); err != nil {
			log.Printf("Gagal menerapkan anti-jailbreak untuk %s: %v", member.User.ID, err)
		} else {
			log.Printf("Anti-jailbreak: Member %s yang rejoin langsung dipakaikan kembali role kriminal.", member.User.ID)
		}
		return
	}

	if err := h.CmdCtx.Roles.SyncKarmaRole(s, member.GuildID, member.User.ID, 0); err != nil {
		log.Printf("Gagal sinkronisasi karma awal untuk %s: %v", member.User.ID, err)
	}

	pesanSapaan := fmt.Sprintf("Halo <@%s>, selamat datang di server GaCor! 🍻 *Have fun!*", member.User.ID)
	if _, err := s.ChannelMessageSend(config.ChannelChatLobby, pesanSapaan); err != nil {
		log.Printf("Gagal mengirim pesan sambutan untuk %s: %v", member.User.Username, err)
	}
}
