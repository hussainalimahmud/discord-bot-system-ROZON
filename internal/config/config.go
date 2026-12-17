package config

const (
	GuildID           = "GUILD_ID_DISINI"
	ChannelChatLobby  = "CHANNEL_LOBBY_ID"
	ChannelLogAdmin   = "CHANNEL_LOG_ADMIN_ID"
	ChannelPengumuman = "CHANNEL_PENGUMUMAN_ID"
	ChannelAdmin      = "CHANNEL_ADMIN_ID"
	ChannelNewMember  = "CHANNEL_NEW_MEMBER_ID"

	AdminRoleID     = "ROLE_ADMIN_BESAR_ID"
	MagangRoleID    = "ROLE_AKSES_BOT_ID"
	StageShowRoleID = "ROLE_AKSES_STAGE_ID"
	MemberRoleID    = "ROLE_MEMBER_ID"
	BotMemberRoleID = "ROLE_BOT_MEMBER_ID"
	CriminalRoleID  = "ROLE_KRIMINAL_ID"
	BoosterRoleID   = "ROLE_VIP_BOOSTER_ID"

	AssetsDir        = "assets"
	LogoFileName     = "logo.jpeg"
	DatabaseFileName = "database.db"

	CommandPing  = "!uhuy"
	CommandLogin = "!login"
	CommandNobar = "!nobar"
	CommandRules = "g!aturan"
)

var RoleTingkatanIDs = []string{
	"ROLE_ADMIN_ID",     // Admin
	"ROLE_MODERATOR_ID", // Moderator
	"ROLE_HELPER_ID",    // Helper
	"ROLE_LEGEND_ID",    // Legend (730 hari)
	"ROLE_VETERAN_ID",   // Veteran (365 hari)
	"ROLE_SENIOR_ID",    // Senior (90 hari)
}

var (
	KataSapaan = []string{"halo", "hai"}
	KataPamit  = []string{"dadah", "bye"}
	KataBuruk  = []string{"contohkatakasar1", "contohkatakasar2"}

	KarmaRoleIDs = []string{
		"ROLE_KARMA_SANGAT_BAIK_ID", // >= 100 poin
		"ROLE_KARMA_BAIK_ID",        // >= 30 poin
		"ROLE_KARMA_NETRAL_ID",      // >= 0 poin
		"ROLE_KARMA_TIDAK_BAIK_ID",  // >= -50 poin
		"ROLE_KARMA_JAHAT_ID",       // < -50 poin
	}
)
