package services

import (
	"github.com/bwmarrin/discordgo"

	"rozon-go-bot/internal/config"
)

type RoleService struct{}

func NewRoleService() *RoleService {
	return &RoleService{}
}

func (s *RoleService) KarmaTierIndex(points int64) int {
	switch {
	case points >= 100:
		return 0
	case points >= 30:
		return 1
	case points >= 0:
		return 2
	case points >= -50:
		return 3
	default:
		return 4
	}
}

func (s *RoleService) SyncKarmaRole(session *discordgo.Session, guildID, userID string, points int64) error {
	member, err := session.GuildMember(guildID, userID)
	if err != nil {
		return err
	}
	if ContainsString(member.Roles, config.CriminalRoleID) {
		return nil
	}

	targetIdx := s.KarmaTierIndex(points)
	if targetIdx < 0 || targetIdx >= len(config.KarmaRoleIDs) {
		return nil
	}
	targetRoleID := config.KarmaRoleIDs[targetIdx]

	if ContainsString(member.Roles, targetRoleID) {
		return nil
	}

	for idx, rID := range config.KarmaRoleIDs {
		if idx == targetIdx {
			continue
		}
		if ContainsString(member.Roles, rID) {
			_ = session.GuildMemberRoleRemove(guildID, userID, rID)
		}
	}

	return session.GuildMemberRoleAdd(guildID, userID, targetRoleID)
}

// RestorePrisonerRoles restores a prisoner's saved roles while syncing BoosterRoleID to their current boost or permanent VIP status.
func (s *RoleService) RestorePrisonerRoles(session *discordgo.Session, guildID, userID string, savedRoles []string, isPermVIP bool) (vipAdded bool, vipRemoved bool, err error) {
	roles := make([]string, 0, len(savedRoles)+1)
	hadBooster := false
	for _, r := range savedRoles {
		if r == "" || r == config.CriminalRoleID {
			continue
		}
		if r == config.BoosterRoleID {
			hadBooster = true
		}
		roles = append(roles, r)
	}

	shouldHaveVIP := isPermVIP
	if member, gErr := session.GuildMember(guildID, userID); gErr == nil && member != nil {
		if member.PremiumSince != nil {
			shouldHaveVIP = true
		}
		if shouldHaveVIP && !hadBooster {
			roles = append(roles, config.BoosterRoleID)
			vipAdded = true
		} else if !shouldHaveVIP && hadBooster {
			filtered := roles[:0]
			for _, r := range roles {
				if r != config.BoosterRoleID {
					filtered = append(filtered, r)
				}
			}
			roles = filtered
			vipRemoved = true
		}
	} else if isPermVIP && !hadBooster {
		roles = append(roles, config.BoosterRoleID)
		vipAdded = true
	}

	if _, err = session.GuildMemberEdit(guildID, userID, &discordgo.GuildMemberParams{Roles: &roles}); err != nil {
		return false, false, err
	}
	return vipAdded, vipRemoved, nil
}

func ContainsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}
