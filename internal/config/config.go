package config

const (
	GuildID              = "1391320327727874140"
	ChannelTempatDiskusi = "1488802893535383652"
	ChannelChatLobby     = "1573668726426046586"
	ChannelBotCommand    = "1485494878787080372"
	ChannelLogAdmin      = "1488827224667979796"
	ChannelPengumuman    = "1473616544541184132"
	ChannelDemo          = "1498704235661885520"

	AdminRoleID      = "1473580861638180999" // 『 👑 』ADMIN BESAR
	BotMemberRoleID  = "1485493464581013554" // 『 ⚜️ 』BOT MEMBER
	MagangRoleID     = "1500026903031976006" // 「 🎟️ 」Akses Bot
	StageShowRoleID  = "1519009937169322204" // 「 📺 」Akses Stage
	BoosterRoleID    = "1473609680592044175" // 「 💵 」VIP
	StaffAdminRoleID = "1473582851667525799" // 『 🎖️ 』Admin
	ModeratorRoleID  = "1473591222311325797" // 「 🐦‍🔥 」Moderator
	HelperRoleID     = "1473606924535730260" // 「 🎮 」Helper
	LegendRoleID     = "1572839076006989824" // 「 ❄️ 」Legend
	VeteranRoleID    = "1510674888191508490" // 「 💠 」Veteran
	SeniorRoleID     = "1525513464380920028" // 「 🍀 」Senior
	MemberRoleID     = "1485105412310175755" // 「 🪽 」Member
	CriminalRoleID   = "1474163414526853373" // 「 ☠️ 」kriminal

	KarmaSangatBaikRoleID = "1488819248871636992" // 「 😇 」sangat baik
	KarmaBaikRoleID       = "1488817458994216992" // 「 ☺️ 」orang baik
	KarmaNetralRoleID     = "1488817829049270372" // 「 😐 」netral
	KarmaTidakBaikRoleID  = "1488818776475566251" // 「 😠 」tidak baik
	KarmaJahatRoleID      = "1488818365576384512" // 「 😈 」orang jahat

	AssetsDir        = "assets"
	LogoFileName     = "logo.jpeg"
	DatabaseFileName = "database.db"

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
	KataSapaan = []string{"hello", "halo", "hi", "hey", "hallo", "hai", "hay", "hii"}
	KataPamit  = []string{"wes sek", "dadah", "bye", "off dlu", "off dulu", "off dulu ya", "off dulu lah", "sampai jumpa", "sampai nanti", "udahan dulu", "udahan dulu ya", "dada", "dadah"}
	KataBuruk  = []string{"miskin", "jembot", "kontol", "pler", "peler", "memek", "bajingan", "bangsat", "anjing", "babi", "goblok", "tolol", "idiot", "brengsek", "sialan", "yatim", "bego", "bangke", "anjeng", "anjer", "anjir", "perek", "puki", "pepek", "ngentot", "ngentod", "ngewe", "asu", "tai", "cuki", "poke", "jancok", "jancuk", "cok", "cuk", "palak"}
)
