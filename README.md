# ROZON.go

Bot Discord berbasis Go (Golang) untuk manajemen server komunitas, moderasi, sistem poin, tiket bantuan, dan otomatisasi server—dirancang ringan untuk berjalan stabil di hosting berkapasitas kecil (**100 MB RAM**).

<p align="center">
  <a href="https://github.com/hussainalimahmud/discord-bot-system-ROZON/archive/refs/heads/main.zip">
    <img src="https://img.shields.io/badge/Download-Source%20Code%20(ZIP)-2ea44f?style=for-the-badge&logo=github" alt="Download ZIP">
  </a>
</p>

## Fitur Utama

- **Slash Commands**: `/poin`, `/admin_poin`, `/admin_chat`, `/admin_role`, `/akses_bot`, `/bersihkan`, `/pengingat`, `/penjara`, `/undian`, `/info_bot`, `/hapus_channel`.
- **Text Triggers**: `!uhuy`, `!login`, `!nobar` (cooldown 30 detik), `g!aturan` (cooldown 60 detik), serta balasan sapaan otomatis dan salam pamit.
- **Panel Tiket Bantuan**: Pembuatan tiket privat dengan admin (setup lewat `/admin_chat setup_tiket`), pelacakan aktivitas di SQLite, dan pembersihan otomatis tiket tidak aktif.
- **Sistem Poin & Karma Role**: Poin bertambah saat chat dan berkurang jika terdeteksi berkata toxic. Role Karma menyesuaikan poin otomatis, lengkap dengan laporan toxic embed ke log admin.
- **Sistem Keamanan Anti-Spam & Satpam Voice**:
  - Deteksi chat *flood* dan *duplikat* bertingkat (peringatan → timeout → eskalasi 3x timeout dalam 24 jam menjadi **auto-penjara 1 hari**).
  - Deteksi spam *soundboard* (timeout 1 menit + potong 2 poin) dan spam keluar/masuk voice channel.
  - Aturan pengusiran Satpam berdasarkan pemanggil (Admin Besar vs Admin Magang) serta auto-disconnect jika voice channel kosong 2 menit 30 detik atau dihapus.
- **Penjara & Anti-Jailbreak (`/penjara`)**: Menyita role lama ke SQLite, memasang role kriminal, memulihkan role otomatis saat bebas, serta memasang kembali role kriminal jika tahanan *rejoin*.
- **VIP Booster & VIP Permanen**: Member yang boost server otomatis mendapat role VIP; mendukung VIP permanen (misal donatur) via `/admin_role` yang disimpan di SQLite, tetap disita sementara saat dipenjara dan kembali saat bebas.
- **Sistem Auto-Promotion & Sinkronisasi**: Sinkronisasi satu kali jalan per halaman 1.000 member untuk Karma, Pangkat (`Senior`/`Veteran`/`Legend` berdasar lama bergabung), VIP Booster, dan Penjara.
- **Pengumuman Versi Otomatis**: Mengirim 1x embed update ke channel pengumuman saat bot online dengan versi baru dari `internal/config/version.go`.

---

## Daftar Command Slash

| Command | Akses | Deskripsi |
| --- | --- | --- |
| `/info_bot` | Semua Member (Publik: Admin) | Menampilkan informasi dan daftar fitur bot |
| `/poin` | Semua Member (Publik: Admin) | Cek poin pribadi dan top leaderboard |
| `/pengingat` | Lihat: Semua, Tambah/Hapus: Admin | Mengatur jadwal dan pengingat |
| `/undian` | Semua Member | Mengacak urutan peserta secara langsung |
| `/admin_chat` | Admin Besar & Admin Magang | Setup tiket bantuan, printer ANSI, panggil/usir Satpam |
| `/bersihkan` | Admin Besar & Admin Magang | Menghapus pesan channel massal (maks. 100) |
| `/penjara` | Admin Besar & Admin Magang | Memenjarakan, membebaskan, dan melihat daftar tahanan |
| `/admin_poin` | Admin Besar | Menambah atau mengurangi poin member |
| `/admin_role` | Admin Besar | Memberi, mencabut, dan melihat role member (termasuk VIP permanen) |
| `/akses_bot` | Admin Besar | Mengelola akses Admin Magang |
| `/hapus_channel` | Admin Besar | Menghapus channel dengan konfirmasi bertingkat |

---

## Persyaratan

Sebelum menjalankan bot, pastikan kamu memiliki:

- [Go](https://go.dev/dl/) dengan versi yang sesuai dengan `go.mod` (`1.25.0`).
- **Discord Bot Token** dari Discord Developer Portal.
- Bot Discord yang sudah ditambahkan ke server dengan izin yang sesuai.

---

## Mendapatkan Discord Bot Token

1. Buka **Discord Developer Portal**.
2. Buat aplikasi baru atau pilih aplikasi bot yang sudah ada.
3. Buka bagian **Bot**.
4. Salin token bot dan simpan di file `.env`:
   ```env
   DISCORD_TOKEN=token_bot_kamu_di_sini
   ```

> **Penting:** Jangan pernah mengunggah file `.env` ke repository publik dan jangan membagikan token bot kepada orang lain.

---

## Discord Intents dan Permissions

Pastikan bot memiliki *intents* dan *permissions* yang dibutuhkan oleh fitur yang digunakan:

**Privileged / Gateway Intents:**
- Server Members Intent
- Message Content Intent
- Guild Voice States Intent

**Permissions:**
- View Channels
- Send Messages
- Manage Roles
- Moderate Members
- Manage Channels

*(Kebutuhan sebenarnya bergantung pada implementasi kode dan konfigurasi server. Berikan bot hanya izin yang diperlukan.)*

---

## Persiapan & Konfigurasi

1. **Pengaturan Token (`.env`)**: Buat file bernama `.env` di folder utama project, lalu isi `DISCORD_TOKEN=token_bot_kamu_di_sini`.
2. **Pengaturan Data Server (`internal/config/config.go`)**: Sesuaikan ID Guild (Server), ID Channel, ID Role, daftar kata sapaan, pamitan, dan filter kata kasar, serta teks aturan (`GetRulesEmbed` di `internal/commands/common.go`) sesuai kebutuhan server kamu.

---

## Jalankan Lokal

Setelah konfigurasi di atas selesai, jalankan perintah berikut di terminal:

```bash
go mod tidy
go run .
```

Atau build menjadi binary terlebih dahulu:

```bash
go build -o rozon-go-bot .
./rozon-go-bot
```

---

## Catatan Deploy & Database

- Project ini menggunakan driver SQLite pure Go (`modernc.org/sqlite`) sehingga aman untuk environment deploy yang tidak mendukung CGO. Semua data tersimpan otomatis di `database.db`.
- Pastikan file `assets/logo.jpeg` tersedia di folder project agar thumbnail pada command `/info_bot` tetap muncul.
- Saat melakukan update kode ke server/hosting (seperti Discloud atau VPS), **jangan menimpa file `database.db`** yang sudah berjalan di server agar data poin, tahanan, pengingat, dan VIP permanen tidak ter-reset. Selalu backup database sebelum update.

---

## Teknologi

- **Bahasa**: Go `1.25.0`
- **Discord Library**: `github.com/bwmarrin/discordgo`
- **Database**: SQLite (`modernc.org/sqlite`, mode WAL)
- **Env Loader**: `github.com/joho/godotenv`

---

## Dokumentasi Tambahan

- `STRUKTUR.md` — Penjelasan arsitektur dan tanggung jawab tiap folder/file.
- `VERSION.md` — Riwayat perubahan teknis (*append-only*) beserta aturan penulisan versi.
