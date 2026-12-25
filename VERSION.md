# VERSION

## 📌 Aturan & Instruksi Penulisan `VERSION.md`

Bagi siapa pun (termasuk AI Assistant) yang memperbarui atau mencatat di file ini, **wajib mematuhi aturan berikut**:

1. **Sifat Append-Only (Hanya Menambahkan di Paling Bawah)**:
   - **DILARANG MENGEDIT ATAU MENGHAPUS** entri catatan yang sudah ditulis sebelumnya, meskipun ada perubahan rencana, koreksi, atau pembatalan kode.
   - Catatan versi baru ditambahkan di bagian paling bawah riwayat.

2. **Jika Terjadi Perubahan atau Pembatalan (*Revert*)**:
   - Jangan hapus atau ubah catatan sebelumnya.
   - Tambahkan entri baru di bagian paling bawah dengan keterangan yang jelas, misalnya `[REVERT] Mengembalikan perubahan X menjadi Y karena alasan Z`.

3. **Format Entri Log**:
   - **1 Perubahan = 1 Versi = 1 Blok Entri**: Setiap perubahan ditulis dalam blok entrinya masing-masing dengan nomor versi yang unik (tidak boleh ada nomor versi kembar).
   - **`Alasan` WAJIB Diisi**: Setiap entri wajib menyertakan alasan—terutama untuk perilaku atau batasan yang memang **disengaja**—agar di sesi berikutnya tidak menganggap keputusan desain tersebut sebagai bug atau celah.

   ```markdown
   ### Generasi <MAJOR> - <Bahasa Pemrograman>

   [YYYY-MM-DD] [VERSI: <MAJOR>.0-<MINOR>.0-<KATEGORI>] - <Judul Perubahan>
   - **Generasi Sebelumnya**: Bahasa Pemrograman yang lama.
   - **Alasan**: Penjelasan mengapa memakai/mengganti bahasa pemrograman ini.
    
   #### Fitur <MAJOR>.<MINOR> - <Nama Kelompok Fitur>

   [YYYY-MM-DD] [VERSI: <MAJOR>.<MINOR>.0-<KATEGORI>] [TIPE: TAMBAH / UBAH / HAPUS / REVERT] - <Judul Perubahan>
   - **File Terkait**: `path/to/file.go`
   - **Fitur (F)** / **Perbaikan (B)**:
     - Rincian perubahan yang dilakukan (atau pakai **Sebelum** & **Sesudah** jika perlu).
   - **Alasan**: Penjelasan mengapa perubahan ini dibuat atau sengaja diatur demikian.

   ##### Patch <MAJOR>.<MINOR>.<PATCH> - <Judul Singkat Patch>

   [YYYY-MM-DD] [VERSI: <MAJOR>.<MINOR>.<PATCH>-<KATEGORI>] [TIPE: UBAH / TAMBAH / HAPUS / REVERT] - <Judul Patch (opsional: sebut Fitur X.Y jika menyentuh fitur lama)>
   - **File Terkait**: `path/to/file.go`
   - **Perbaikan (B)** / **Perubahan**:
     - Rincian perbaikan atau penyesuaian (atau pakai **Sebelum** & **Sesudah** jika perlu).
   - **Alasan**: Penjelasan mengapa perbaikan/keputusan ini dilakukan.
   ```

4. **Aturan Nomor Versi (`MAJOR.MINOR.PATCH-KATEGORI`)**:
   - **MAJOR (Angka 1)**: Generasi bahasa pemrograman (misal `1` = Go).
   - **MINOR (Angka 2)**: Tambahan **fitur baru** pada generasi bahasa tersebut. Naik `+1` dan `PATCH` kembali ke `0` setiap kali menambah fitur baru (termasuk fitur baru yang dibuat untuk menutup celah, bukan sekadar fix/tweak kecil).
   - **PATCH (Angka 3)**: Perbaikan (*bugfix*), penyesuaian kecil, optimasi, atau tambal celah tanpa fitur baru ataupun yang sudah ada. Naik `+1` dari versi terakhir.
   - **Prinsip Selalu Maju (*Monotonic*)**: Nomor versi **tidak pernah mundur**. Jika posisi sudah di `1.3.0` (atau `1.4.1`) lalu ada perbaikan pada fitur lama (misal Fitur `1.2`), versinya tetap lanjut ke `1.3.1` / `1.4.2` (jika patch) atau `1.4.0` / `1.5.0` (jika fitur baru)—bukan balik ke `1.2.x`.
   - **Angka Keempat (Opsional)**: Tidak perlu dipakai sehari-hari; hanya untuk tahapan/hotfix darurat jika benar-benar dibutuhkan (misal `1.2.1.1-B`).
   - **Kode Kategori**: `F` fitur, `B` bugfix, `S` keamanan, `O` optimasi, `R` refactor, `M` migration. Dapat digabung dalam satu versi jika update mencakup beberapa kategori (contoh: `1.3.0-FB`).

5. **Penanda Deploy (`[DEPLOY]`)**:
   - **[DEPLOY]** di baris baru tepat di bawah entri terakhir yang sudah di-deploy ke server.
   - **Cara Kerja**:
     - Penanda deploy menandai **batas versi terakhir yang sudah live** di server.
     - Saat mengisi `internal/config/version.go`, `PreviousBotVersion` **wajib** memakai versi yang tepat memiliki penanda deploy tersebut, dan `UpdateNotes` merangkum seluruh perubahan **setelah** penanda deploy itu (kecuali jika perubahan memang sengaja tidak diumumkan ke member).
   - **Aturan Ketat Edit**:
     - **DILARANG MEMINDAHKAN ATAU MENGGESER** penanda deploy ke versi lain.
     - **WAJIB** baca bagian paling bawah `VERSION.md` terlebih dahulu sebelum menambah entri baru, lalu tempel entri baru **di bawah** penanda deploy yang sudah ada.

6. **Keamanan dan Privasi**:
   - Jangan pernah mencatat token, secret, password, isi `.env`, atau data sensitif lainnya.

## Riwayat update =====================================================================================================================================================

### Generasi 1 - Go

[2026-05-01] [VERSI: 1.0.0-M] - Migrasi kode dari python ke golang
   - **Generasi Sebelumnya**: Python.
   - **Alasan**: Penggunaan RAM lebih ringan.

#### Fitur 1.1 - Pengelolaan Satpam Voice

[2026-12-13] [VERSI: 1.1.0-F] [TIPE: TAMBAH] - Pembatasan Pengusiran Satpam Berdasarkan Pemanggil
- **File Terkait**: `internal/services/guard_service.go`, `internal/commands/common.go`, `internal/commands/admin_chat.go`, `main.go`
- **Sebelum**: Semua Admin Besar dan Admin Magang yang memiliki akses dapat mengusir Satpam, tanpa memeriksa siapa yang memanggilnya.
- **Sesudah**: Bot menyimpan jenis pemanggil dan ID voice channel yang ditempati di memori. Jika Satpam dipanggil Admin Besar, hanya Admin Besar yang dapat mengusirnya. Jika dipanggil Admin Magang, Admin Besar atau Admin Magang dapat mengusirnya.
- **Alasan**: Menyamakan aturan pengelolaan Satpam Go dengan perilaku yang sudah diterapkan di Rust. Data ini bersifat sementara di RAM dan tidak menambah tabel database.

##### Patch 1.1.1 - Keluar Otomatis Saat Voice Channel Dihapus

[2026-12-13] [VERSI: 1.1.1-B] [TIPE: TAMBAH] - Keluar Otomatis Saat Voice Channel Dihapus
- **File Terkait**: `internal/services/guard_service.go`, `internal/events/interaction.go`
- **Sebelum**: Jika voice channel yang ditempati Satpam dihapus, bot hanya mengandalkan pengecekan berkala untuk mengetahui bahwa koneksi voice sudah tidak aktif.
- **Sesudah**: Saat Discord mengirim event penghapusan channel, bot membandingkan ID channel tersebut dengan voice channel Satpam. Bot langsung mencoba keluar dan membersihkan data pemilik jika channel yang dihapus adalah channel yang ditempatinya; jika berbeda, bot tetap terhubung.
- **Alasan**: Menangani penghapusan channel secara langsung tanpa menambah loop pengecekan atau penggunaan RAM berkala. Event yang sama berlaku untuk penghapusan manual maupun melalui command bot.

##### Patch 1.1.2 - Perbaikan Pemanggilan Handler

[2026-12-13] [VERSI: 1.1.2-B] [TIPE: UBAH] - Meneruskan Context pada Dispatcher Satpam
- **File Terkait**: `internal/commands/registry.go`
- **Sebelum**: Dispatcher memanggil handler Satpam dengan dua argumen, meskipun fungsi sudah membutuhkan `Context` untuk aturan pemanggil.
- **Sesudah**: Dispatcher meneruskan `Context`, session Discord, dan interaction ke handler panggil serta usir Satpam.
- **Alasan**: Memperbaiki error kompilasi akibat jumlah argumen yang tidak sesuai.

##### Patch 1.1.3 - Pemantauan Voice Berbasis Event

[2026-12-13] [VERSI: 1.1.3-B] [TIPE: UBAH] - Mengganti Pemeriksaan Voice Berkala dengan Event Listener
- **File Terkait**: `internal/events/ready.go`, `internal/events/handler.go`, `internal/events/voice_guard.go`
- **Sebelum**: Bot memeriksa kondisi voice setiap satu menit, sehingga mulai menghitung channel kosong bisa terlambat.
- **Sesudah**: Bot memakai event perubahan voice untuk langsung mengetahui saat anggota masuk, keluar, atau pindah. Timer 2 menit 30 detik hanya berjalan saat channel penjaga kosong dan dibatalkan saat anggota kembali.
- **Alasan**: Membuat respons lebih cepat dan menghindari pemeriksaan voice berkala.

##### Patch 1.1.4 - Konfirmasi dan Reset Status Satpam

[2026-12-13] [VERSI: 1.1.4-B] [TIPE: UBAH] - Memastikan Status Panggil Satpam Sesuai Kondisi Voice
- **File Terkait**: `internal/commands/admin_chat.go`, `internal/services/guard_service.go`, `internal/events/voice_guard.go`, `internal/events/ready.go`
- **Sebelum**: Status penjaga dicatat segera setelah permintaan join dikirim. Setelah bot restart, identitas pemanggil sebelumnya hilang dari RAM.
- **Sesudah**: Status baru dicatat setelah event mengonfirmasi bot masuk ke channel tujuan. Status pemanggil direset saat bot online kembali; panggilan baru menetapkan pemilik baru.
- **Alasan**: Mencegah status penjaga keliru dan memastikan aturan pengusiran memakai pemanggil dari sesi yang aktif.

#### Fitur 1.2 - Penyimpanan Tiket dan Pengumuman Versi

[2026-12-13] [VERSI: 1.2.0-F] [TIPE: TAMBAH] - Menyimpan Aktivitas Tiket Setelah Restart
- **File Terkait**: `internal/database/database.go`, `internal/repositories/ticket_repository.go`, `internal/services/ticket_service.go`, `main.go`, `internal/events/ready.go`, `internal/events/message.go`, `internal/commands/admin_chat.go`, `internal/events/interaction.go`
- **Sebelum**: Waktu aktivitas tiket hanya disimpan di RAM dan hilang saat bot restart.
- **Sesudah**: Aktivitas tiket disimpan di tabel `ticket_activity` dan dimuat kembali saat startup. Tiket lama dengan awalan `tiket-` yang belum tercatat juga mulai dilacak.
- **Alasan**: Melanjutkan pembersihan otomatis tiket tidak aktif setelah bot restart.

[2026-12-13] [VERSI: 1.2.1-F] [TIPE: TAMBAH] - Pengumuman Update Versi dalam Embed
- **File Terkait**: `internal/config/version.go`, `internal/database/database.go`, `internal/repositories/update_repository.go`, `internal/events/update_announcement.go`, `internal/events/ready.go`, `main.go`, `internal/commands/common.go`, `internal/events/handler.go`
- **Sebelum**: Bot belum mengirim pengumuman versi otomatis atau menyimpan versi yang sudah diumumkan.
- **Sesudah**: Bot mengirim embed update satu kali per versi ke channel pengumuman. Tabel `bot_updates` mencatat versi, ID pesan, dan waktu pengiriman.
- **Alasan**: Memberi tahu anggota server tentang versi dan perubahan yang dibawa setiap rilis.

##### Patch 1.2.2 - Menjaga Data saat Aksi Discord Gagal

[2026-12-13] [VERSI: 1.2.2-B] [TIPE: UBAH] - Mempertahankan Data Tahanan dan Pengingat saat Aksi Discord Gagal
- **File Terkait**: `internal/commands/penjara.go`, `internal/events/ready.go`
- **Sebelum**: Catatan tahanan atau pengingat dapat dihapus meskipun Discord gagal memulihkan role atau mengirim pesan.
- **Sesudah**: Data tahanan dipertahankan jika pemulihan role gagal dan dicoba lagi pada siklus berikutnya. Pengingat baru dihapus setelah pesan berhasil dikirim.
- **Alasan**: Mencegah data hilang saat request Discord gagal.

##### Patch 1.2.3 - Validasi Durasi Penjara

[2026-12-13] [VERSI: 1.2.3-B] [TIPE: UBAH] - Menolak Durasi Penjara yang Typo
- **File Terkait**: `internal/commands/penjara.go`
- **Sebelum**: Durasi typo atau tidak valid dapat dianggap sebagai hukuman permanen.
- **Sesudah**: Durasi typo/tidak valid dan durasi terlalu besar ditolak dengan pesan format yang benar. Input kosong tetap berarti permanen.
- **Alasan**: Mencegah member terhukum permanen akibat salah ketik argumen durasi.
- **[DEPLOY]**

#### Fitur 1.3 - Peningkatan Anti-Spam Chat dan Eskalasi Penjara

[2026-12-13] [VERSI: 1.3.0-F] [TIPE: TAMBAH] - Cooldown Trigger Chat dan Eskalasi 3x Timeout ke Penjara 1 Hari
- **File Terkait**: `internal/services/anti_spam_service.go`, `internal/events/message.go`
- **Sebelum**: Trigger `!uhuy`, `!login`, dan `!nobar` belum memiliki cooldown sehingga berpotensi dipakai untuk spam `@everyone`. Selain itu, pelanggaran spam berulang setelah timeout hanya mengulang timeout tanpa eskalasi penjara.
- **Sesudah**: Trigger berawalan `!` kini memiliki cooldown 30 detik (kecuali Admin), sementara `g!aturan` tetap 1 menit. Member yang mengulang spam setelah terkena timeout tidak lagi mendapat peringatan pertama, dan pada timeout ke-3 dalam 24 jam otomatis masuk penjara selama 1 hari dengan pencatatan log admin. Sisa data counter dan cooldown di RAM ikut dibersihkan oleh `CleanPeriodic` serta maintenance berkala.
- **Alasan**: Mencegah penyalahgunaan trigger `@everyone`, memberi efek jera bertingkat bagi pelaku spam berulang, dan tetap hemat RAM (batas 100 MB).

##### Patch 1.3.1 - Pengecualian Pesan Tanpa Teks dari Deteksi Duplikat

[2026-12-13] [VERSI: 1.3.1-B] [TIPE: UBAH] - Pengecualian Pesan Tanpa Teks dari Deteksi Duplikat
- **File Terkait**: `internal/services/anti_spam_service.go`
- **Sebelum**: Pesan tanpa teks (seperti gambar, GIF, atau stiker berbeda) memiliki nilai normalisasi kosong yang sama, sehingga 3 media dalam 8 detik dianggap spam duplikat.
- **Sesudah**: Deteksi spam duplikat hanya berlaku untuk pesan yang memiliki teks. Pesan tanpa teks tetap dihitung pada batas flood.
- **Alasan**: Mencegah member terkena hukuman duplikat saat mengirim beberapa gambar atau stiker berbeda.

#### Fitur 1.4 - Role Otomatis Booster

[2026-12-13] [VERSI: 1.4.0-F] [TIPE: TAMBAH] - Memberi Role VIP Otomatis kepada Booster
- **File Terkait**: `internal/config/config.go`, `internal/events/handler.go`, `internal/events/booster.go`, `internal/config/version.go`
- **Fitur (F)**:
  - Bot memberikan role 「 💵 」VIP (`1473609680592044175`) saat member mulai boost server.
  - Bot mencabut role VIP saat boost member berakhir.
- **Alasan**: Memberikan tanda VIP secara otomatis berdasarkan status boost server tanpa pemeriksaan berkala atau penyimpanan data tambahan.

##### Patch 1.4.1 - Sinkronisasi Ulang Role Booster saat Maintenance

[2026-12-13] [VERSI: 1.4.1-B] [TIPE: UBAH] - Memulihkan Role VIP Booster yang Terlewat
- **File Terkait**: `internal/events/booster.go`, `internal/events/ready.go`, `internal/config/version.go`
- **Perubahan**:
  - Maintenance saat startup dan setiap 24 jam mencocokkan role VIP dengan status boost terbaru dari Discord.
  - Member diproses per halaman 1.000 data, tanpa mengumpulkan seluruh daftar member di memori fitur ini.
- **Alasan**: Memulihkan role yang tertinggal jika bot offline ketika status boost berubah, sambil membatasi penggunaan memori tambahan.

#### Fitur 1.5 - Anti-Spam Keluar-Masuk Voice

[2026-12-13] [VERSI: 1.5.0-F] [TIPE: TAMBAH] - Peringatan dan Timeout untuk Spam Keluar-Masuk Voice
- **File Terkait**: `internal/services/anti_spam_service.go`, `internal/events/voice_guard.go`, `internal/config/version.go`
- **Fitur (F)**:
  - Di voice channel yang sedang dijaga Satpam, 6 aksi masuk/keluar dalam 10 detik memicu peringatan.
  - Jika member melakukan 2 aksi tambahan dalam 10 detik setelah peringatan, bot memberi timeout 1 menit.
  - Perpindahan langsung antar-channel tidak dihitung. Catatan aksi disimpan sementara per member dan dibersihkan oleh maintenance.
- **Alasan**: Mengurangi spam keluar-masuk tanpa menghukum perpindahan channel biasa, dengan batas memori yang mengikuti jendela deteksi singkat.

##### Patch 1.5.1 - Penyesuaian Jendela Deteksi Voice

[2026-12-13] [VERSI: 1.5.1-B] [TIPE: UBAH] - Mengubah Jendela Enam Aksi Menjadi 15 Detik
- **File Terkait**: `internal/services/anti_spam_service.go`, `internal/config/version.go`
- **Perubahan**: Jendela untuk mendeteksi 6 aksi keluar/masuk diperpanjang dari 10 menjadi 15 detik. Jendela 10 detik untuk 2 aksi setelah peringatan tetap.
- **Alasan**: Memberi waktu lebih longgar untuk mendeteksi pola spam keluar-masuk yang berulang.
- **[DEPLOY]**

##### Patch 1.5.2 - Embed Log Auto-Disconnect Satpam

[2026-12-16] [VERSI: 1.5.2-R] [TIPE: UBAH] - Mengubah Notifikasi Auto-Disconnect Satpam Menjadi Embed
- **File Terkait**: `internal/events/voice_guard.go`, `internal/config/version.go`
- **Perubahan**:
  - Notifikasi otomatis saat Satpam keluar karena voice channel kosong selama 2 menit 30 detik diubah dari teks biasa menjadi embed **"💤 Satpam ROZON Keluar Otomatis"** lengkap dengan field Voice Channel, Status, dan timestamp di `ChannelLogAdmin`.
- **Alasan**: Menyeragamkan tampilan log admin Satpam dengan log embed lainnya agar lebih rapi dan mudah dibaca.

##### Patch 1.5.3 - Optimasi Sinkronisasi Sekali Jalan & Penyitaan VIP Tahanan

[2026-12-16] [VERSI: 1.5.3-OB] [TIPE: UBAH] - Penyatuan Sinkronisasi Role, Penyitaan VIP Tahanan, dan Ringkasan Log
- **File Terkait**: `internal/events/ready.go`, `internal/events/booster.go`, `internal/services/anti_spam_service.go`, `internal/commands/penjara.go`, `internal/events/message.go`, `internal/config/version.go`
- **Perbaikan (B)** / **Perubahan**:
  - Sinkronisasi Karma, Pangkat, VIP Booster, dan Penjara digabung menjadi satu kali scan per halaman (1.000 member) tanpa menumpuk daftar member di RAM, dengan 1 kali query `PrisonerRepo.ListAll()` di awal.
  - Role VIP booster tidak diberikan dan otomatis dicabut/disita jika member berstatus tahanan penjara.
  - Log console `[Sinkronisasi]` menampilkan ringkasan jumlah tanpa ID user untuk kenaikan Pangkat (`Senior`/`Veteran`/`Legend`), Role VIP (`Masuk`/`Bertahan`/`Keluar`), dan Role Penjara (`Masuk`/`Bertahan`/`Keluar`), dengan counter sementara yang di-reset setiap selesai scan.
- **Alasan**: Menghemat pemakaian RAM (batas 100 MB) dan request API Discord, memastikan tahanan tidak tetap memegang role VIP saat dipenjara, serta menjaga log console tetap informatif tanpa membocorkan ID user.

##### Patch 1.5.4 - Perbaikan Tabrakan Role Penjara dengan Karma, VIP, Rejoin, dan /admin_role

[2026-12-16] [VERSI: 1.5.4-B] [TIPE: UBAH] - Pencegahan Konflik Role Penjara dengan Karma, VIP Booster, Rejoin, dan /admin_role
- **File Terkait**: `internal/services/role_service.go`, `internal/commands/penjara.go`, `internal/events/ready.go`, `internal/events/member.go`, `internal/commands/admin_role.go`, `internal/config/version.go`
- **Perbaikan (B)**:
  - `SyncKarmaRole` melewati member yang sedang memakai `CriminalRoleID` agar tahanan tidak menerima role Karma.
  - `RestorePrisonerRoles` menyelaraskan `BoosterRoleID` dengan status boost terkini (`PremiumSince != nil`) saat tahanan dibebaskan secara manual maupun otomatis.
  - `OnGuildMemberAdd` mengecek status tahanan lebih dulu sebelum `SyncKarmaRole` dan melewati karma awal serta sambutan lobby jika member berstatus tahanan saat rejoin.
  - `/admin_role` memblokir `CriminalRoleID` agar hanya dikelola melalui `/penjara`.
- **Alasan**: Mencegah kebocoran atau bentrokan role pada member berstatus tahanan serta menjaga konsistensi data penjara di SQLite dengan role di Discord.

#### Fitur 1.6 - VIP Permanen via /admin_role

[2026-12-16] [VERSI: 1.6.0-F] [TIPE: TAMBAH] - Penyimpanan Role VIP Permanen di SQLite untuk Donatur dan Input /admin_role
- **File Terkait**: `internal/database/database.go`, `internal/repositories/vip_repository.go`, `internal/commands/common.go`, `internal/commands/registry.go`, `internal/commands/admin_role.go`, `internal/commands/penjara.go`, `internal/services/role_service.go`, `internal/events/booster.go`, `internal/events/ready.go`, `internal/config/version.go`, `main.go`
- **Fitur (F)**:
  - Menambahkan tabel SQLite `permanent_vip` dan `VIPRepository` untuk menyimpan member VIP permanen.
  - `/admin_role tambah` dengan `BoosterRoleID` otomatis mencatat member ke `permanent_vip`, dan `/admin_role cabut` menghapusnya.
  - `OnGuildMemberUpdate`, `[Sinkronisasi]`, dan `RestorePrisonerRoles` mempertahankan `BoosterRoleID` bagi member di `permanent_vip` walau tidak boost server, sambil tetap menyita role VIP di Discord selama dipenjara dan mengembalikannya saat bebas.
- **Alasan**: Memungkinkan pemberian role VIP permanen kepada donatur (seperti Saweria) tanpa perlu boost server, tetap hemat RAM karena disimpan di SQLite, dan tetap patuh pada aturan penyitaan role penjara.
- **[DEPLOY]**

##### Patch 1.6.1 - Pembersihan Log Console Soundboard & Standardisasi Embed Log Admin

[2026-12-17] [VERSI: 1.6.1-R] [TIPE: UBAH] - Pengurangan Log Debug Console dan Penyeragaman Embed ke ChannelLogAdmin
- **File Terkait**: `internal/events/voice.go`, `internal/events/voice_guard.go`, `internal/config/version.go`
- **Perubahan**:
  - Menghapus log `[DEBUG]` soundboard dan log console saat timeout di `voice.go` agar console Discloud tidak penuh.
  - Menambahkan `sendVoiceJoinLeaveAdminLog` di `voice_guard.go` agar timeout spam keluar/masuk voice tercatat sebagai embed di `ChannelLogAdmin`.
  - Mengubah `[SYSTEM ALERT]` soundboard di `voice.go` menjadi `ChannelMessageSendEmbed` sehingga 100% pesan ke `ChannelLogAdmin` berbentuk embed.
- **Alasan**: Menjaga log console Discloud tetap ringkas dan memastikan seluruh catatan hukuman maupun peringatan sistem di `ChannelLogAdmin` tampil seragam dalam bentuk embed.

##### Patch 1.6.2 - Pemisahan Role Kenaikan (Senior, Veteran, Legend) dari Role Staff

[2026-12-17] [VERSI: 1.6.2-R] [TIPE: UBAH] - Memisahkan Role Kenaikan Pangkat dari Role Staff di Config dan Sinkronisasi
- **File Terkait**: `internal/config/config.go`, `internal/events/ready.go`, `internal/commands/admin_role.go`, `internal/config/version.go`
- **Perubahan**:
  - Memisahkan `LegendRoleID`, `VeteranRoleID`, dan `SeniorRoleID` ke konstanta tersendiri serta `RoleKenaikanIDs` di `config.go`.
  - Memindahkan `StaffAdminRoleID`, `ModeratorRoleID`, dan `HelperRoleID` ke blok konstanta role umum bersama `MemberRoleID` dan `BoosterRoleID`, serta mengelompokkannya dalam `RoleStaffIDs`.
  - Menghapus pengecualian `isStaff` pada `runPromotionScan()` di `ready.go` sehingga member yang memiliki role Admin, Moderator, Helper, atau role lainnya tetap menerima kenaikan pangkat Senior/Veteran/Legend otomatis.
  - Memperbarui `/admin_role` agar penukaran otomatis hanya berlaku di dalam masing-masing kelompok (`RoleKenaikanIDs` atau `RoleStaffIDs`), bukan saling menghapus antara role staff dan role kenaikan.
- **Alasan**: Role kenaikan pangkat murni hanya untuk Senior, Veteran, dan Legend berdasarkan lama bergabung, sehingga staff maupun member dengan role lain tetap mendapatkan role kenaikan tanpa saling bentrok.

##### Patch 1.6.3 - Pengecualian Anti-Spam Chat untuk Channel Bot Command

[2026-12-17] [VERSI: 1.6.3-B] [TIPE: UBAH] - Membebaskan ChannelBotCommand dari Deteksi Spam Chat
- **File Terkait**: `internal/events/message.go`, `internal/config/config.go`, `internal/config/version.go`
- **Perubahan**:
  - Menambahkan pengecualian `m.ChannelID != config.ChannelBotCommand` pada pengecekan anti-spam chat (`flood` dan `duplicate`) di `OnMessageCreate`.
- **Alasan**: Channel bot command memang sering digunakan untuk menjalankan command berulang-ulang, sehingga sengaja dibebaskan dari penalti anti-spam chat (bukan celah/bug).

##### Patch 1.6.4 - Menonaktifkan Trigger Chat di Channel Tempat Diskusi

[2026-12-17] [VERSI: 1.6.4-B] [TIPE: UBAH] - Menonaktifkan Trigger Chat di ChannelTempatDiskusi dengan Tetap Mempertahankan Sapaan dan Pamit
- **File Terkait**: `internal/events/message.go`, `internal/config/version.go`
- **Perubahan**:
  - Menambahkan pengecekan `m.ChannelID == config.ChannelTempatDiskusi` pada `OnMessageCreate` untuk menonaktifkan trigger `!uhuy`, `!login`, `!nobar`, dan `g!aturan` di channel diskusi.
  - Balasan sapaan (`IsGreeting`) dan salam pamit (`IsFarewell`) tetap aktif di `ChannelTempatDiskusi`.
- **Alasan**: Menjaga obrolan di channel diskusi tetap rapi dari balasan trigger atau `@everyone` tanpa menghilangkan interaksi sapaan dan pamit member.
- **[DEPLOY]**

##### Patch 1.6.5 - Embed Pengumuman Jadwal Publik

[2026-12-17] [VERSI: 1.6.5-R] [TIPE: UBAH] - Mengubah Pengumuman Jadwal Publik Menjadi Embed di ChannelPengumuman
- **File Terkait**: `internal/events/ready.go`, `internal/config/version.go`
- **Perubahan**:
  - Mengubah pengiriman pengingat publik (`r.IsPublic`) pada `startDeadlineChecker()` di `ready.go` dari pesan teks biasa menjadi `ChannelMessageSendComplex` dengan ping `@everyone` dan embed berjudul `📢 PENGUMUMAN JADWAL!`, deskripsi `**<tugas>** sudah tiba chuyy!`, serta field Tanggal dan Pembuat.
- **Alasan**: Membuat tampilan pengumuman jadwal publik di `ChannelPengumuman` lebih rapi dan konsisten dengan pengingat privat yang sudah berbentuk embed, tanpa menghilangkan notifikasi `@everyone`.
- **[DEPLOY]**

##### Patch 1.6.6 - Memperbesar Teks Deskripsi Embed Pengumuman Jadwal Publik

[2026-12-17] [VERSI: 1.6.6-R] [TIPE: UBAH] - Menambahkan Heading Markdown pada Deskripsi Embed Pengumuman Publik
- **File Terkait**: `internal/events/ready.go`, `internal/config/version.go`
- **Perubahan**:
  - Mengubah format `Description` pada embed pengumuman jadwal publik di `ready.go` menjadi `## **<tugas>** sudah tiba chuyy!` agar ukuran teks lebih besar dan menonjol di Discord.
- **Alasan**: Memudahkan member membaca isi pengumuman jadwal secara cepat di `ChannelPengumuman`.

##### Patch 1.6.7 - Menyederhanakan Deskripsi Embed Pengumuman Publik

[2026-12-17] [VERSI: 1.6.7-R] [TIPE: UBAH] - Menghapus Teks "sudah tiba chuyy!" pada Deskripsi Embed Pengumuman Publik
- **File Terkait**: `internal/events/ready.go`
- **Perubahan**:
  - Mengubah format `Description` pada embed pengumuman jadwal publik di `ready.go` menjadi `## **<tugas>**` (tanpa tambahan teks `sudah tiba chuyy!`).
- **Alasan**: Membuat tampilan isi pengumuman jadwal lebih ringkas, fokus pada nama jadwal/kegiatan, dan sengaja tidak dicatat ke `version.go` atas permintaan pemilik bot.

#### Fitur 1.7 - Embed Sambutan Awal Saat Database Versi Kosong

[2026-12-18] [VERSI: 1.7.0-F] [TIPE: TAMBAH] - Membedakan Pengumuman Awal Bot Baru Aktif Ketika Tabel `bot_updates` Masih Kosong
- **File Terkait**: `internal/repositories/update_repository.go`, `internal/events/update_announcement.go`, `internal/config/version.go`
- **Fitur (F)**:
  - Menambahkan `HasAnyAnnouncement()` pada `UpdateRepository` untuk mengecek apakah tabel `bot_updates` di SQLite masih kosong.
  - Jika `bot_updates` kosong (dan marker versi saat ini belum ada di `#pengumuman`), `announceCurrentUpdate` mengirim embed **"🎉 Bot ROZON Telah Ditambahkan!"** (berisi versi awal dan panduan `/info_bot`) lalu mencatatnya ke `bot_updates`.
  - Jika `bot_updates` sudah memiliki riwayat versi sebelumnya, bot tetap mengirim embed pembaruan normal **"🚀 Pembaruan Bot ROZON"**.
- **Alasan**: Agar saat bot pertama kali dipasang di server atau dijalankan dengan database baru, pengumuman yang tampil adalah sambutan bot ditambahkan—bukan seolah-olah update dari versi lama.

#### Fitur 1.8 - Edit Pengingat pada /pengingat

[2026-12-25] [VERSI: 1.8.0-F] [TIPE: TAMBAH] - Penambahan Aksi `edit` pada Command `/pengingat` untuk Mengubah Tugas, Waktu, atau Mode
- **File Terkait**: `internal/repositories/reminder_repository.go`, `internal/services/reminder_service.go`, `internal/commands/registry.go`, `internal/commands/pengingat.go`, `internal/config/version.go`
- **Fitur (F)**:
  - Menambahkan `UpdateByID` pada `ReminderRepository` dan `ReminderService` untuk memperbarui isi pengingat langsung di SQLite.
  - Menambahkan pilihan aksi `edit` (`Edit Pengingat (Khusus Admin)`) pada `/pengingat` di `registry.go` dan `HandlePengingat`.
  - Admin Besar dan Admin Magang dapat mengubah `tugas`, `waktu` (`DD-MM-YYYY HH:MM`), atau `tampilkan` (`privat`/`publik`) berdasarkan nomor `id` dari `/pengingat list` tanpa harus menghapus dan membuat ulang jadwal.
- **Alasan**: Memudahkan admin memperbaiki salah ketik nama jadwal, menggeser waktu, atau mengganti mode publik/privat secara langsung di SQLite tanpa menambah beban RAM.
- **[DEPLOY]**

##### Patch 1.8.1 - Perbaikan Batas 25 Field pada /pengingat list

[2026-12-25] [VERSI: 1.8.1-B] [TIPE: UBAH] - Mengubah Format Daftar /pengingat list dari Embed Fields ke Embed Description agar Tidak Terkena Limit 25 Field
- **File Terkait**: `internal/commands/pengingat.go`, `internal/config/version.go`
- **Perubahan**:
  - Mengubah `listPengingat` di `pengingat.go` agar menyusun daftar jadwal di `Description` (dengan pemecahan otomatis hingga beberapa embed jika melebihi 3.800 karakter) alih-alih menggunakan `embed.Fields` yang dibatasi maksimal 25 field oleh Discord.
  - Menambahkan penanganan error pada `InteractionResponseEdit` agar interaksi tidak menggantung jika terjadi penolakan dari API Discord.
- **Alasan**: Ketika jumlah pengingat melebihi 25 item, Discord menolak embed dengan lebih dari 25 field sehingga respons `/pengingat list` terlihat terus loading tanpa selesai.

