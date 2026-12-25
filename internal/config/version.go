package config

// Update the version and release notes before preparing a new bot release.
const (
	BotVersion         = "1.8.0-F"
	PreviousBotVersion = "1.6.5-R"
	UpdateType         = "Fitur Baru + Perbaikan"
)

var UpdateNotes = []string{
	"Menambah fitur edit pengingat (`/pengingat aksi:edit`) untuk mengubah nama tugas, waktu, atau mode publik/privat langsung tanpa menghapus jadwal.",
	"Menambah pengumuman sambutan otomatis saat bot pertama kali aktif dengan database versi yang masih kosong.",
	"Menyederhanakan dan memperbesar tampilan teks pada embed pengumuman jadwal publik.",
}

func UpdateMarker() string {
	return "ROZON_UPDATE:" + BotVersion
}
