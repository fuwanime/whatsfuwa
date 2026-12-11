# WhatsFuwa Desktop

Aplikasi desktop WhatsApp ringan berbasis **Wails v3 + Go + TypeScript/JavaScript**. Backend memakai `internal/app` yang sama dengan TUI: sesi SQLite, cache chat, reconnect, riwayat, outbox, dan media tidak diduplikasi.

## Fitur

- Pairing QR langsung di jendela aplikasi.
- Daftar chat, pencarian, unread badge, dan status koneksi.
- Pesan teks, reply, reaksi masuk, edit/hapus yang diterima, dan delivery/read receipt.
- Foto profil kontak/grup tampil di daftar chat, header percakapan, dan Status; cache privat `0600`, refresh 6 jam, fallback inisial.
- Halaman Pengaturan Material 3: Profil (About dan kode kontak), Privasi (10 setting WhatsApp), Grup, dan Komunitas. Profil kontak dapat dibuka dari header chat.
- Group Settings: ubah nama/deskripsi/foto, kunci info, mode pengumuman, persetujuan bergabung, izin menambah anggota, pesan sementara, link undangan, kelola role anggota, setujui/tolak permintaan bergabung, dan keluar grup.
- Komunitas: lihat komunitas dan grup anak, buat komunitas, serta buat grup yang terhubung ke komunitas.
- Lampiran melalui native file picker; foto dan stiker tampil otomatis di bubble saat terlihat, video diputar langsung di dialog media.
- Kirim stiker WebP (maksimum 1 MiB, 512×512) dan terima stiker animasi/diam.
- Tab Status 24 jam: daftar update kontak, viewer teks/foto/video, tanda sudah dilihat, dan composer untuk membagikan teks atau media.
- Riwayat 50 pesan on-demand dan outbox teks offline dengan retry eksplisit.
- Data sesi yang sama dengan TUI. **Jangan jalankan desktop dan TUI bersamaan pada folder sesi yang sama.**

## Batasan Status, stiker, dan grup

- Status hanya ditangkap saat WhatsFuwa online; riwayat status lama tidak diminta ulang dari ponsel.
- Cache status dibatasi 100 post dan otomatis menghapus post yang lewat 24 jam.
- Stiker harus berupa WebP valid. Gambar JPG/PNG tidak dikonversi otomatis menjadi stiker.
- Media status dan chat diunduh saat diperlukan, lalu disimpan dengan permission privat. Tidak ada URL media publik yang bisa di-stream langsung dari WhatsApp.
- Balasan ke status dari kontak belum dibuat sebagai thread khusus; balasan tetap dapat dikirim sebagai chat biasa.
- Aksi grup mengikuti role akun di WhatsApp. Admin bisa mengubah info/foto/pengaturan, mengelola anggota, serta menyetujui permintaan bergabung; anggota biasa hanya melihat.
- Permintaan bergabung hanya dimuat saat mode persetujuan aktif dan akun berperan admin.
- Pesan sementara saat ini diatur untuk grup; setting per chat langsung belum dibuat.
- Beberapa opsi privasi dapat dibatasi oleh WhatsApp (misalnya status read receipt); error dari server ditampilkan apa adanya, bukan diterima secara diam-diam.
- Belum ada halaman notifikasi/tema/aplikasi lokal. Halaman Pengaturan hanya menampilkan fitur yang benar-benar didukung backend.

## Desain Material 3 Expressive

Desktop memakai token semantik Material 3, bukan warna komponen hardcoded:

- Skema tonal light/dark dengan color roles `primary`, `surface-container-*`, `on-*`, dan `outline-variant`.
- Roboto Flex variable dibundel lokal; build tidak membutuhkan Google Fonts.
- Shape scale Expressive hingga corner 48px, bubble asimetris, FAB dinamis, dan state layer tonal.
- Navigation rail pada layar lebar berubah menjadi bottom navigation pada lebar compact.
- Motion memakai easing emphasized dan overshoot ringan, dengan fallback `prefers-reduced-motion`.
- Hierarki list-detail, empty state, dialog, form, dan pairing memakai pola komponen MD3.

Screenshot audit ada di `dist/`: `whatsfuwa-m3-empty.png`, `whatsfuwa-m3-conversation.png`, `whatsfuwa-m3-pairing.png`, `whatsfuwa-m3-settings.png`, dan `whatsfuwa-m3-group-settings.png`.

## Menjalankan dari source

Prasyarat: Go 1.26+, Node.js/npm, Wails CLI v3.0.0, compiler C, GTK4, dan WebKitGTK 6.0.

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0
cd desktop
wails3 dev
```

Ubuntu 24.04+ / Debian 13+:

```bash
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev nsis
```

## Test dan build

```bash
cd desktop
go test .
wails3 build
```

Build production menjalankan binding generator, `npm install`, dan Vite. Folder `frontend/bindings` adalah hasil generate; jangan diedit manual.

## Paket Linux `.deb`

```bash
cd desktop
wails3 task linux:create:deb
```

Hasil: `desktop/bin/whatsfuwa.deb`.

```bash
sudo apt install ./desktop/bin/whatsfuwa.deb
whatsfuwa
```

Paket menyatakan dependensi `libgtk-4-1` dan `libwebkitgtk-6.0-4`, memasang launcher WhatsFuwa, ikon, dan binary di `/usr/local/bin/whatsfuwa`.

## Installer Windows `.exe`

Dari Linux dengan NSIS terpasang:

```bash
cd desktop
wails3 package GOOS=windows ARCH=amd64 INSTALL_SCOPE=user
```

Hasil: `desktop/bin/whatsfuwa-amd64-installer.exe`. Installer memakai scope per-user di `%LOCALAPPDATA%\Programs\WhatsFuwa`, tidak meminta UAC, membuat shortcut, uninstaller, dan menyertakan bootstrapper Microsoft Edge WebView2.

## Data dan privasi

Secara default data berada di:

- Linux: `~/.config/whatsfuwa/`
- macOS: `~/Library/Application Support/whatsfuwa/`
- Windows: `%AppData%\whatsfuwa\`

Override dengan `WHATSFUWA_DATA_DIR`. Folder berisi sesi dan chat sensitif; jangan dibagikan atau di-commit.

## Catatan kompatibilitas Linux

Pada sistem dengan AppArmor yang membatasi unprivileged user namespaces, WebKitGTK dapat gagal dengan `bwrap: setting up uid map: Permission denied`. Launcher WhatsFuwa menjalankan `WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS=1` secara khusus untuk aplikasi ini agar WebView dapat berjalan tanpa mengubah sysctl global. UI WhatsFuwa hanya memuat aset lokal yang dibundel, bukan halaman web remote.

Jika menjalankan binary desktop secara manual pada sistem tersebut:

```bash
WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS=1 /usr/local/bin/whatsfuwa
```

Perintah `whatsfuwa` tanpa path absolut dapat menunjuk binary TUI lama di `~/.local/bin/whatsfuwa`; launcher desktop selalu memakai `/usr/local/bin/whatsfuwa`.

## Batas verifikasi

- Service Go, frontend production build, Linux binary, struktur `.deb`, dan Windows PE/NSIS build dapat diverifikasi tanpa akun.
- Smoke test GUI Linux dilakukan lewat Xvfb dengan data sementara.
- Pairing akun nyata dan installer yang dijalankan di Windows nyata tetap merupakan verifikasi terpisah; keberhasilan cross-build bukan bukti keduanya.
