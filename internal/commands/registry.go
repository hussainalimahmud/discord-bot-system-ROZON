package commands

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
)

var adminPerms = int64(discordgo.PermissionAdministrator)

func ApplicationCommands() []*discordgo.ApplicationCommand {
	adminPoinOpts := []*discordgo.ApplicationCommandOption{
		{
			Type:        discordgo.ApplicationCommandOptionString,
			Name:        "aksi",
			Description: "Pilih aksi poin",
			Required:    true,
			Choices: []*discordgo.ApplicationCommandOptionChoice{
				{Name: "Tambah Poin", Value: "beri"},
				{Name: "Kurangi Poin", Value: "kurangi"},
			},
		},
		{Type: discordgo.ApplicationCommandOptionInteger, Name: "jumlah", Description: "Jumlah poin", Required: true},
		{Type: discordgo.ApplicationCommandOptionUser, Name: "member", Description: "Member tujuan", Required: true},
	}
	for idx := 2; idx <= 10; idx++ {
		adminPoinOpts = append(adminPoinOpts, &discordgo.ApplicationCommandOption{
			Type:        discordgo.ApplicationCommandOptionUser,
			Name:        fmt.Sprintf("member_%d", idx),
			Description: fmt.Sprintf("Member tambahan #%d (Opsional)", idx),
			Required:    false,
		})
	}

	adminRoleOpts := []*discordgo.ApplicationCommandOption{
		{
			Type:        discordgo.ApplicationCommandOptionString,
			Name:        "aksi",
			Description: "Pilih aksi role",
			Required:    true,
			Choices: []*discordgo.ApplicationCommandOptionChoice{
				{Name: "Berikan Role", Value: "tambah"},
				{Name: "Cabut Role", Value: "cabut"},
				{Name: "Lihat Role Member", Value: "lihat"},
			},
		},
		{Type: discordgo.ApplicationCommandOptionUser, Name: "member", Description: "Member tujuan", Required: true},
	}
	for idx := 2; idx <= 10; idx++ {
		adminRoleOpts = append(adminRoleOpts, &discordgo.ApplicationCommandOption{
			Type:        discordgo.ApplicationCommandOptionUser,
			Name:        fmt.Sprintf("member_%d", idx),
			Description: fmt.Sprintf("Member tambahan #%d (Opsional)", idx),
			Required:    false,
		})
	}
	for idx := 1; idx <= 10; idx++ {
		adminRoleOpts = append(adminRoleOpts, &discordgo.ApplicationCommandOption{
			Type:        discordgo.ApplicationCommandOptionRole,
			Name:        fmt.Sprintf("role_%d", idx),
			Description: fmt.Sprintf("Role #%d (Opsional untuk aksi Lihat)", idx),
			Required:    false,
		})
	}

	aksesBotOpts := []*discordgo.ApplicationCommandOption{
		{
			Type:        discordgo.ApplicationCommandOptionString,
			Name:        "aksi",
			Description: "Pilih aksi akses",
			Required:    true,
			Choices: []*discordgo.ApplicationCommandOptionChoice{
				{Name: "Berikan Akses Bot", Value: "beri"},
				{Name: "Cabut Akses Bot", Value: "cabut"},
				{Name: "Lihat Daftar Admin Magang", Value: "list"},
			},
		},
	}
	for idx := 1; idx <= 10; idx++ {
		aksesBotOpts = append(aksesBotOpts, &discordgo.ApplicationCommandOption{
			Type:        discordgo.ApplicationCommandOptionUser,
			Name:        fmt.Sprintf("member_%d", idx),
			Description: fmt.Sprintf("Member tujuan #%d (Kosongkan jika memilih aksi List)", idx),
			Required:    false,
		})
	}

	hapusChannelOpts := make([]*discordgo.ApplicationCommandOption, 0, 10)
	for idx := 1; idx <= 10; idx++ {
		hapusChannelOpts = append(hapusChannelOpts, &discordgo.ApplicationCommandOption{
			Type:        discordgo.ApplicationCommandOptionChannel,
			Name:        fmt.Sprintf("channel_%d", idx),
			Description: fmt.Sprintf("Channel #%d yang mau dihapus (Kosongkan semua untuk channel ini)", idx),
			Required:    false,
		})
	}

	penjaraOpts := []*discordgo.ApplicationCommandOption{
		{
			Type:        discordgo.ApplicationCommandOptionString,
			Name:        "aksi",
			Description: "Pilih aksi penjara",
			Required:    true,
			Choices: []*discordgo.ApplicationCommandOptionChoice{
				{Name: "Penjarakan Member", Value: "penjara"},
				{Name: "Bebaskan Member", Value: "bebaskan"},
				{Name: "Lihat Daftar Tahanan", Value: "daftar"},
			},
		},
		{
			Type:        discordgo.ApplicationCommandOptionString,
			Name:        "durasi",
			Description: "Durasi penjara (contoh: 1hari, 2jam, 30menit, infinite). Kosong = permanen",
			Required:    false,
		},
	}
	for idx := 1; idx <= 10; idx++ {
		penjaraOpts = append(penjaraOpts, &discordgo.ApplicationCommandOption{
			Type:        discordgo.ApplicationCommandOptionUser,
			Name:        fmt.Sprintf("member_%d", idx),
			Description: fmt.Sprintf("Member tujuan #%d (Kosongkan jika melihat daftar)", idx),
			Required:    false,
		})
	}

	return []*discordgo.ApplicationCommand{
		{
			Name:        "info_bot",
			Description: "Lihat informasi, panduan, dan daftar fitur bot ROZON",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "tampilkan",
					Description: "Tampilkan secara Publik atau Privat? (Publik khusus Admin)",
					Required:    false,
					Choices: []*discordgo.ApplicationCommandOptionChoice{
						{Name: "Privat (Hanya aku)", Value: "privat"},
						{Name: "Publik (Semua orang - Khusus Admin)", Value: "publik"},
					},
				},
			},
		},
		{
			Name:        "poin",
			Description: "Cek dan lihat peringkat poin server",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "aksi",
					Description: "Pilih aksi yang mau dilakukan",
					Required:    true,
					Choices: []*discordgo.ApplicationCommandOptionChoice{
						{Name: "Cek Poin Pribadi", Value: "cek"},
						{Name: "Lihat Top Poin", Value: "top"},
					},
				},
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "tampilkan",
					Description: "Tampilkan secara Publik atau Pribadi? (Khusus Top Poin)",
					Required:    false,
					Choices: []*discordgo.ApplicationCommandOptionChoice{
						{Name: "Privat (Hanya aku)", Value: "privat"},
						{Name: "Publik (Semua orang - Khusus Admin)", Value: "publik"},
					},
				},
			},
		},
		{
			Name:                     "admin_poin",
			Description:              "Manajemen Poin (Khusus Admin Besar Asli)",
			DefaultMemberPermissions: &adminPerms,
			Options:                  adminPoinOpts,
		},
		{
			Name:                     "admin_role",
			Description:              "Manajemen Role Member (Khusus Admin Besar Asli)",
			DefaultMemberPermissions: &adminPerms,
			Options:                  adminRoleOpts,
		},
		{
			Name:                     "akses_bot",
			Description:              "Manajemen akses kelola bot ke admin magang (Khusus Admin Besar Asli)",
			DefaultMemberPermissions: &adminPerms,
			Options:                  aksesBotOpts,
		},
		{
			Name:                     "hapus_channel",
			Description:              "Hapus channel ini atau channel lain (Khusus Admin Besar)",
			DefaultMemberPermissions: &adminPerms,
			Options:                  hapusChannelOpts,
		},
		{
			Name:        "bersihkan",
			Description: "Sapu jagat chat di channel ini (Akses Admin & Magang)",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "mode",
					Description: "Hapus dari yang terbaru atau terlama?",
					Required:    true,
					Choices: []*discordgo.ApplicationCommandOptionChoice{
						{Name: "Pesan Terlama (Paling atas)", Value: "terlama"},
						{Name: "Pesan Terbaru (Paling bawah)", Value: "terbaru"},
					},
				},
				{
					Type:        discordgo.ApplicationCommandOptionInteger,
					Name:        "jumlah",
					Description: "Jumlah chat yang mau dihapus (Maksimal 100)",
					Required:    true,
				},
			},
		},
		{
			Name:        "admin_chat",
			Description: "Manajemen Chat & UI (Akses Admin & Magang)",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "aksi",
					Description: "Pilih menu yang mau dimunculkan",
					Required:    true,
					Choices: []*discordgo.ApplicationCommandOptionChoice{
						{Name: "Setup Tiket Bantuan", Value: "setup_tiket"},
						{Name: "Kirim Pesan Printer", Value: "printer"},
						{Name: "Panggil Satpam Anti-Spam", Value: "panggil_satpam"},
						{Name: "Usir Satpam Anti-Spam", Value: "usir_satpam"},
					},
				},
				{Type: discordgo.ApplicationCommandOptionString, Name: "teks_printer", Description: "Teks untuk printer (Opsional, khusus aksi printer)", Required: false},
			},
		},
		{
			Name:        "pengingat",
			Description: "Atur tenggat waktu atau jadwal",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "aksi",
					Description: "Pilih aksi pengingat",
					Required:    true,
					Choices: []*discordgo.ApplicationCommandOptionChoice{
						{Name: "Buat Pengingat Baru (Khusus Admin)", Value: "tambah"},
						{Name: "Lihat Daftar Pengingat", Value: "list"},
						{Name: "Edit Pengingat (Khusus Admin)", Value: "edit"},
						{Name: "Hapus Pengingat (Khusus Admin)", Value: "hapus"},
					},
				},
				{Type: discordgo.ApplicationCommandOptionString, Name: "tugas", Description: "Nama tugas/kegiatan (Khusus Tambah & Edit)", Required: false},
				{Type: discordgo.ApplicationCommandOptionString, Name: "waktu", Description: "Format: DD-MM-YYYY HH:MM (Khusus Tambah & Edit)", Required: false},
				{Type: discordgo.ApplicationCommandOptionString, Name: "id", Description: "ID Pengingat (contoh: 1 atau 1,2,3 - Maks 5, Khusus Edit & Hapus)", Required: false},
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "tampilkan",
					Description: "Tampilkan List/Mode Publik/Privat? (Publik cuma buat Admin)",
					Required:    false,
					Choices: []*discordgo.ApplicationCommandOptionChoice{
						{Name: "Privat (Hanya aku)", Value: "privat"},
						{Name: "Publik (Semua orang)", Value: "publik"},
					},
				},
			},
		},
		{
			Name:        "undian",
			Description: "Sistem undian (Acak urutan langsung)",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "peserta",
					Description: "Tag semua peserta (contoh: @A @B @C)",
					Required:    true,
				},
			},
		},
		{
			Name:        "penjara",
			Description: "Penjarakan atau bebaskan member (Akses Admin & Magang)",
			Options:     penjaraOpts,
		},
	}
}

func Dispatch(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate) {
	switch i.ApplicationCommandData().Name {
	case "poin":
		HandlePoin(ctx, s, i)
	case "admin_poin":
		HandleAdminPoin(ctx, s, i)
	case "admin_chat":
		HandleAdminChat(ctx, s, i)
	case "admin_role":
		HandleAdminRole(ctx, s, i)
	case "akses_bot":
		HandleAksesBot(s, i)
	case "info_bot":
		HandleInfoBot(s, i)
	case "hapus_channel":
		if !RequireAdminBesarOnly(s, i) {
			return
		}
		HandleDeleteChannel(ctx, s, i)
	case "pengingat":
		HandlePengingat(ctx, s, i)
	case "bersihkan":
		HandleBersihkan(s, i)
	case "undian":
		HandleUndian(s, i)
	case "penjara":
		HandlePenjara(ctx, s, i)
	case "panggil_bot_antispam":
		HandlePanggilBotAntispam(ctx, s, i)
	case "usir_bot_antispam":
		HandleUsirBotAntispam(ctx, s, i)
	}
}
