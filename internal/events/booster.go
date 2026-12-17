package events

import (
	"log"

	"github.com/bwmarrin/discordgo"

	"rozon-go-bot/internal/config"
	"rozon-go-bot/internal/services"
)

func (h *Handler) OnGuildMemberUpdate(s *discordgo.Session, update *discordgo.GuildMemberUpdate) {
	if update == nil || update.Member == nil || update.Member.User == nil {
		return
	}

	if update.GuildID != config.GuildID || update.Member.User.Bot {
		return
	}

	wasBoosting := update.BeforeUpdate != nil && update.BeforeUpdate.PremiumSince != nil
	isBoosting := update.Member.PremiumSince != nil
	if wasBoosting == isBoosting {
		return
	}

	if isBoosting {
		if services.ContainsString(update.Member.Roles, config.CriminalRoleID) {
			return
		}
		if jailed, err := h.CmdCtx.PrisonerRepo.Exists(update.Member.User.ID); err == nil && jailed {
			return
		}
		if err := s.GuildMemberRoleAdd(update.GuildID, update.Member.User.ID, config.BoosterRoleID); err != nil {
			log.Printf("Gagal memberi role VIP booster kepada %s: %v", update.Member.User.ID, err)
			return
		}

		h.CmdCtx.AntiSpam.RecordVIPChange(true)
		log.Printf("Role VIP booster diberikan kepada %s.", update.Member.User.ID)
		return
	}

	if h.CmdCtx.VIPRepo != nil {
		if isPerm, err := h.CmdCtx.VIPRepo.Exists(update.Member.User.ID); err == nil && isPerm {
			return
		}
	}

	if err := s.GuildMemberRoleRemove(update.GuildID, update.Member.User.ID, config.BoosterRoleID); err != nil {
		log.Printf("Gagal mencabut role VIP booster dari %s: %v", update.Member.User.ID, err)
		return
	}

	h.CmdCtx.AntiSpam.RecordVIPChange(false)
	log.Printf("Role VIP booster dicabut dari %s.", update.Member.User.ID)
}
