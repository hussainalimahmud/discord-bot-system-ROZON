package config

const (
	//guild/channel IDs
	GuildID              = "YOUR_GUILD_ID"
	ChannelTempatDiskusi = "CHANNEL_ID_DISCUSSION"
	ChannelChatLobby     = "CHANNEL_ID_CHAT_LOBBY"
	ChannelBotCommand    = "CHANNEL_ID_BOT_COMMAND"
	ChannelLogAdmin      = "CHANNEL_ID_LOG_ADMIN"
	ChannelPengumuman    = "CHANNEL_ID_ANNOUNCEMENT"
	ChannelDemo          = "CHANNEL_ID_DEMO" //temporary channel for testing new features

	//role IDs
	AdminRoleID      = "ROLE_OWNER"
	BotMemberRoleID  = "ROLE_BOT"
	MagangRoleID     = "ROLE_ACCESS_BOT"
	StageShowRoleID  = "ROLE_ACCESS_STAGE"
	BoosterRoleID    = "ROLE_VIP/BOOSTER"
	StaffAdminRoleID = "ROLE_ADMIN"
	ModeratorRoleID  = "ROLE_MODERATOR"
	HelperRoleID     = "ROLE_HELPER"
	LegendRoleID     = "ROLE_LEGEND"
	VeteranRoleID    = "ROLE_VETERAN"
	SeniorRoleID     = "ROLE_SENIOR"
	MemberRoleID     = "ROLE_MEMBER"
	CriminalRoleID   = "ROLE_CRIMINAL"

	//karma roles
	KarmaSangatBaikRoleID = "ROLE_VERY_GOOD"
	KarmaBaikRoleID       = "ROLE_GOOD"
	KarmaNetralRoleID     = "ROLE_NEUTRAL"
	KarmaTidakBaikRoleID  = "ROLE_BAD"
	KarmaJahatRoleID      = "ROLE_EVIL"

	//other configs
	AssetsDir        = "assets"
	LogoFileName     = "logo.jpeg"
	DatabaseFileName = "database.db" //dont change this name unless you know what you're doing, otherwise the bot will create a new database and lose all data

	//trigger commands
	CommandPing  = "!uhuy"
	CommandLogin = "!login"
	CommandNobar = "!nobar"
	CommandRules = "g!aturan"
)

var RoleStaffIDs = []string{
	StaffAdminRoleID,
	ModeratorRoleID,
	HelperRoleID,
}

var RoleKenaikanIDs = []string{
	LegendRoleID,
	VeteranRoleID,
	SeniorRoleID,
}

var KarmaRoleIDs = []string{
	KarmaSangatBaikRoleID,
	KarmaBaikRoleID,
	KarmaNetralRoleID,
	KarmaTidakBaikRoleID,
	KarmaJahatRoleID,
}

var (
	//greetings/farewells/bad words
	KataSapaan = []string{"hallo", ""}
	KataPamit  = []string{"bye", ""}
	KataBuruk  = []string{"d*mn", ""}
)
