# Struktur Folder & File ROZON.go

Dokumen ini menjelaskan susunan dan tanggung jawab berkas yang dibutuhkan untuk membangun dan menjalankan program Go **ROZON.go**. Alur arsitekturnya memisahkan konfigurasi, model data, koneksi & query database, aturan bisnis, command Discord, dan event Discord.

```text
config dan models
        ↓
database dan repositories
        ↓
services
        ↓
commands dan events
        ↓
main.go
```

## Pohon Direktori

```text
ROZON.go/
├── main.go
├── go.mod
├── go.sum
├── .gitignore
├── README.md
├── VERSION.md
├── STRUCTURE.md
├── assets/
│   └── logo.jpeg
└── internal/
    ├── config/
    │   ├── config.go
    │   └── version.go
    ├── models/
    │   ├── user.go
    │   ├── reminder.go
    │   └── prisoner.go
    ├── database/
    │   └── database.go
    ├── repositories/
    │   ├── user_repository.go
    │   ├── reminder_repository.go
    │   ├── prisoner_repository.go
    │   ├── ticket_repository.go
    │   ├── update_repository.go
    │   └── vip_repository.go
    ├── services/
    │   ├── anti_spam_service.go
    │   ├── guard_service.go
    │   ├── point_service.go
    │   ├── reminder_service.go
    │   ├── role_service.go
    │   ├── text_filter_service.go
    │   └── ticket_service.go
    ├── commands/
    │   ├── registry.go
    │   ├── common.go
    │   ├── admin_chat.go
    │   ├── admin_poin.go
    │   ├── admin_role.go
    │   ├── akses_bot.go
    │   ├── pengingat.go
    │   ├── penjara.go
    │   ├── poin.go
    │   ├── undian.go
    │   └── utility.go
    └── events/
        ├── handler.go
        ├── ready.go
        ├── message.go
        ├── member.go
        ├── booster.go
        ├── voice.go
        ├── voice_guard.go
        ├── interaction.go
        └── update_announcement.go
```

## Berkas di Folder Utama

- **`main.go`** — Titik awal program. Membaca `DISCORD_TOKEN` dari `.env`, membuka SQLite, membuat session Discord beserta seluruh repository/service, mendaftarkan handler, mengatur cache pesan (`MaxMessageCount = 10`), menjalankan tugas latar belakang, dan menunggu sinyal shutdown.
- **`go.mod` & `go.sum`** — Modul Go dan daftar dependency beserta checksum-nya (`discordgo`, `godotenv`, `modernc.org/sqlite`).
- **`.gitignore`** — Daftar file/folder lokal yang diabaikan Git (`.env`, `*.db`, binary build, cache, dan folder staging).
- **`README.md`** — Panduan ringkas fitur, daftar command, instalasi lokal, dan deployment.
- **`VERSION.md`** — Catatan riwayat perubahan teknis (*append-only*) beserta aturan penulisan versi.
- **`STRUCTURE.md`** — Dokumen struktur folder dan tanggung jawab berkas ini.
- **`assets/logo.jpeg`** — Aset opsional untuk thumbnail embed `/info_bot`.

## `internal/config` — Konfigurasi & Info Rilis

- **`config.go`** — ID server, channel (`ChannelTempatDiskusi`, `ChannelChatLobby`, `ChannelBotCommand`, `ChannelLogAdmin`, `ChannelPengumuman`), role (termasuk `RoleStaffIDs`, `RoleKenaikanIDs`, dan `KarmaRoleIDs`), nama file database/aset, trigger pesan (`!uhuy`, `!login`, `!nobar`, `g!aturan`), serta daftar kata sapaan/pamit/kasar.
- **`version.go`** — Versi aktif (`BotVersion`), versi deploy sebelumnya (`PreviousBotVersion`), jenis update, dan ringkasan catatan rilis untuk pengumuman otomatis ke Discord.

## `internal/models` — Bentuk Data

- **`user.go`** — Data user, jumlah pesan, dan poin.
- **`reminder.go`** — Data pengingat: pemilik, channel, tugas, waktu, dan status publik.
- **`prisoner.go`** — Data tahanan: role yang disimpan, admin yang memenjarakan, waktu masuk, dan waktu pembebasan.

## `internal/database` — Koneksi & Skema SQLite

- **`database.go`** — Membuka SQLite dengan mode WAL, membatasi koneksi, serta memastikan tabel `users`, `deadlines`, `penjara`, `ticket_activity`, `bot_updates`, dan `permanent_vip` tersedia.

## `internal/repositories` — Akses Query Database

- **`user_repository.go`** — Membaca dan memperbarui poin serta jumlah pesan pada tabel `users`.
- **`reminder_repository.go`** — Menyimpan, membaca, mencari jadwal jatuh tempo, dan menghapus pengingat di `deadlines`.
- **`prisoner_repository.go`** — Menyimpan, membaca, mencari tahanan yang masa hukumannya habis, dan menghapus data di `penjara`.
- **`ticket_repository.go`** — Menyimpan waktu aktivitas terakhir tiket di `ticket_activity` agar pelacakan tetap pulih setelah restart.
- **`update_repository.go`** — Mengecek riwayat pengumuman (`HasAnyAnnouncement`, `WasAnnounced`) serta mencatat versi dan ID pesan pengumuman di `bot_updates` agar pengumuman versi tidak dikirim ganda.
- **`vip_repository.go`** — Menyimpan, mengecek, memuat, dan menghapus daftar VIP permanen pada tabel `permanent_vip`.

## `internal/services` — Aturan Bisnis & State Sementara

- **`anti_spam_service.go`** — Melacak flood/duplikat chat, strike & eskalasi 3x timeout ke penjara 1 hari, spam soundboard, spam keluar/masuk voice, cooldown trigger/rules, token konfirmasi `/hapus_channel`, serta counter sementara `[Sinkronisasi]`.
- **`guard_service.go`** — Menyimpan status sementara Satpam Voice di RAM per guild (pemanggil, voice channel tujuan, dan konfirmasi join).
- **`point_service.go`** — Mengelola pencatatan pesan, perubahan poin, pendaftaran user, dan penyusunan peringkat.
- **`reminder_service.go`** — Validasi dan pengelolaan pengingat melalui `ReminderRepository`.
- **`role_service.go`** — Menentukan tier karma, menyinkronkan role karma (melewati member ber-role kriminal), serta memulihkan role tahanan beserta status VIP (`RestorePrisonerRoles`).
- **`text_filter_service.go`** — Menganalisis pesan untuk kata kasar (dengan normalisasi leetspeak), sapaan, pamit, dan trigger chat.
- **`ticket_service.go`** — Melacak aktivitas tiket di RAM sekaligus menyimpannya ke `TicketRepository`.

## `internal/commands` — Command Slash & Interaksi

- **`registry.go`** — Mendaftarkan daftar slash command ke Discord dan meneruskan interaksi ke handler-nya.
- **`common.go`** — `Context` dependency command, validasi izin Admin Besar/Magang, penolakan target bot, log aktivitas Magang, embed aturan, dan helper respons interaction.
- **`poin.go`** — `/poin`: cek poin pribadi dan top leaderboard.
- **`admin_poin.go`** — `/admin_poin`: tambah/kurangi poin beberapa member.
- **`admin_role.go`** — `/admin_role`: tambah, cabut, dan lihat role member (memblokir role akses bot & kriminal, serta mencatat/mencabut VIP permanen).
- **`akses_bot.go`** — `/akses_bot`: mengelola role akses Admin Magang.
- **`admin_chat.go`** — `/admin_chat`: setup panel tiket, printer ANSI, panggil/usir Satpam, dan tombol tutup tiket.
- **`pengingat.go`** — `/pengingat`: tambah, lihat, dan hapus jadwal.
- **`penjara.go`** — `/penjara`: memenjarakan, membebaskan, dan melihat daftar tahanan.
- **`undian.go`** — `/undian`: mengacak urutan peserta.
- **`utility.go`** — `/info_bot`, `/bersihkan`, dan `/hapus_channel`.

## `internal/events` — Event Discord & Penjadwalan

- **`handler.go`** — Mendaftarkan event handler Discord dan memulai seluruh goroutine latar belakang.
- **`ready.go`** — Mengumumkan versi baru, memulihkan pelacakan tiket, mereset state Satpam dari sesi lama, menyinkronkan slash command, serta menjalankan scheduler pengingat (publik berbentuk embed ke `ChannelPengumuman` & privat ke `ChannelLogAdmin`), pembebasan tahanan, pembersihan tiket, cleanup anti-spam, maintenance 24 jam, dan `[Sinkronisasi]` satu kali jalan (Karma, Pangkat, VIP Booster, Penjara).
- **`message.go`** — Menangani pesan masuk: update aktivitas tiket, anti-spam chat & eskalasi auto-penjara 1 hari (dikecualikan di `ChannelBotCommand`), poin & karma, filter kata kasar, serta auto-reply dengan cooldown (trigger dimatikan di `ChannelTempatDiskusi`, sapaan & pamit tetap aktif).
- **`member.go`** — Menangani member baru: mendaftarkan user, menerapkan anti-jailbreak jika berstatus tahanan saat rejoin, menyinkronkan karma awal, dan mengirim sambutan lobby.
- **`booster.go`** — Menangani event `GuildMemberUpdate` untuk memberi/mencabut role VIP booster secara real-time (dengan pengecekan status penjara dan VIP permanen).
- **`voice.go`** — Mendeteksi spam soundboard saat Satpam berjaga dan mengirim laporan/alert embed ke `ChannelLogAdmin`.
- **`voice_guard.go`** — Memantau keluar/masuk voice channel untuk anti-spam (beserta log embed admin saat timeout) dan auto-disconnect Satpam saat channel kosong 2 menit 30 detik.
- **`interaction.go`** — Meneruskan slash command, tombol, modal, dan menangani penghapusan channel (tiket & Satpam).
- **`update_announcement.go`** — Mengirim embed sambutan awal jika tabel `bot_updates` kosong, atau embed pembaruan 1x per versi ke `ChannelPengumuman` dan mencatatnya ke SQLite.
