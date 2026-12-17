package config

// Update the version and release notes before preparing a new bot release.
const (
	BotVersion         = "1.6.0-F"
	PreviousBotVersion = "1.5.1-B"
	UpdateType         = "Fitur Baru + Perbaikan"
)

var UpdateNotes = []string{
	"Menambah fitur VIP Permanen dari Admin (member tetap mendapat role VIP walaupun tidak sedang boost server).",
	"Role VIP kini disita sementara selama member berada di penjara dan otomatis kembali setelah bebas.",
	"Perbaikan aturan penjara agar role Karma, sambutan member baru, dan pengelolaan role tidak bentrok dengan status tahanan.",
	"Perbaikan tampilan notifikasi log admin menjadi embed serta efisiensi sinkronisasi role server.",
}

func UpdateMarker() string {
	return "ROZON_UPDATE:" + BotVersion
}
