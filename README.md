# Vanessa Laundry — Sistem Informasi Manajemen

Aplikasi web Sistem Informasi Manajemen untuk usaha konvensional Vanessa Laundry, Kelompok 5. Rancangan fitur mengacu pada dokumen Tahap 2 (Analisis Sistem Berjalan) dan Tahap 3 (Perancangan Sistem Usulan).

> **Status proyek:** starter/kerangka awal untuk pengembangan kelompok, bukan aplikasi produksi yang seluruh fiturnya sudah selesai. Beberapa halaman masih berupa placeholder dan beberapa endpoint transaksi belum diaktifkan.

## 1. Teknologi

- Go
- `net/http` untuk HTTP server dan routing
- `html/template` untuk rendering HTML
- MySQL / MariaDB
- `github.com/go-sql-driver/mysql`
- `golang.org/x/crypto/bcrypt` untuk hash dan verifikasi password
- HTML, CSS

## 2. Struktur folder saat ini

```text
vanessa-laundry/
├── cmd/
│   ├── seed-admin/
│   │   └── main.go          # Membuat/memperbarui akun pemilik
│   └── server/
│       └── main.go          # Entry point HTTP server dan handler starter
├── migrations/
│   └── 001_schema.sql       # Membuat database, tabel, dan data master awal
├── static/
│   └── css/
│       └── app.css          # Stylesheet
├── templates/
│   ├── layouts/
│   │   └── base.html
│   └── pages/
│       ├── dashboard.html
│       ├── form.html
│       ├── login.html
│       └── orders.html
├── .env.example             # Template konfigurasi, aman untuk Git
├── .gitignore               # Mengabaikan .env dan file lokal
├── go.mod
└── README.md
```

### Rencana pemisahan kode berikutnya

Agar pekerjaan empat anggota lebih mudah diintegrasikan, kode dapat secara bertahap dipisahkan ke struktur berikut. Folder ini adalah **rencana pengembangan**, belum seluruhnya tersedia/diimplementasikan pada starter sekarang.

```text
internal/
├── config/       # Membaca dan memvalidasi konfigurasi
├── database/     # Koneksi database
├── middleware/   # Autentikasi dan middleware HTTP
├── handler/      # HTTP handler per modul
├── service/      # Aturan bisnis
├── repository/   # Query database
├── model/        # Struct/domain model
└── helper/       # Fungsi pendukung
```

Jangan memindahkan file atau mengubah package secara bersamaan tanpa koordinasi dengan anggota lain. Buat branch untuk pekerjaan masing-masing.

## 3. Persyaratan sebelum menjalankan

Pasang/siapkan:

1. Go (versi yang kompatibel dengan `go.mod`).
2. XAMPP dengan MySQL/MariaDB aktif, atau server MySQL lain.
3. Git.
4. VS Code atau editor Go lainnya.

Periksa instalasi Go:

```powershell
go version
```

## 4. Persiapan database

1. Jalankan MySQL dari XAMPP.
2. Buka `http://localhost/phpmyadmin`.
3. Buka tab **SQL**.
4. Jalankan seluruh isi file `migrations/001_schema.sql`.

Migration membuat database `vanessa_laundry`, tabel-tabel, serta kategori pengeluaran dan dua layanan awal. Tabel utama yang dibuat:

- `pengguna`
- `pelanggan`
- `layanan`
- `mesin`
- `laundry_order`
- `detail_order`
- `riwayat_status`
- `pembayaran`
- `kategori_pengeluaran`
- `pengeluaran`

Jika menggunakan terminal MySQL, contoh:

```powershell
mysql -h 127.0.0.1 -P 3306 -u root -p < migrations/001_schema.sql
```

Sesuaikan port dan kredensial dengan konfigurasi MySQL masing-masing. Pada XAMPP tertentu port bisa `3308`, `3307`, atau `3306`.

## 5. Konfigurasi lokal

Jangan commit file `.env`. File tersebut berisi konfigurasi lokal dan dapat memuat kredensial.

Salin `.env.example` menjadi `.env`:

```powershell
Copy-Item .env.example .env
```

Edit `.env` sesuai konfigurasi komputer masing-masing. Contoh jika MySQL XAMPP memakai port `3308` dan user `root` tidak memakai password:

```env
APP_ADDR=:8080
DB_DSN=root:@tcp(127.0.0.1:3308)/vanessa_laundry?parseTime=true&charset=utf8mb4
```

Jika MySQL memakai password, masukkan password setelah `root:`. Jangan gunakan contoh password sebagai password sungguhan.

### Penting: pemuatan `.env`

Kode starter saat ini **belum memuat file `.env` secara otomatis**. Program membaca `DB_DSN` dan `APP_ADDR` dari environment variable proses. Jadi, di PowerShell atur variabel sebelum menjalankan program:

```powershell
$env:DB_DSN = "root:@tcp(127.0.0.1:3308)/vanessa_laundry?parseTime=true&charset=utf8mb4"
$env:APP_ADDR = ":8080"
```

Ganti port, username, dan password sesuai komputer masing-masing.

`APP_ENV` dan `SESSION_KEY` dicantumkan di `.env.example` sebagai placeholder konfigurasi untuk pengembangan selanjutnya; kode starter saat ini belum menggunakannya. Jangan menganggap keduanya sudah aktif hanya karena ada di file.

## 6. Instal dependency dan jalankan server

Jalankan perintah dari direktori yang berisi `go.mod`:

```powershell
go mod tidy
go run ./cmd/server
```

Jika berhasil, server menampilkan alamat seperti:

```text
Vanessa Laundry berjalan di http://localhost:8080
```

Buka `http://localhost:8080` di browser.

## 7. Membuat akun pemilik

Buka PowerShell lain atau gunakan terminal yang sama (pastikan variabel `DB_DSN` sudah diatur). Atur data akun:

```powershell
$env:ADMIN_USERNAME = "pemilik1"
$env:ADMIN_PASSWORD = "GantiDenganPasswordKuat"
$env:ADMIN_NAME = "Pemilik 1"
```

Kemudian jalankan:

```powershell
go run ./cmd/seed-admin
```

Ulangi dengan username berbeda untuk akun pemilik kedua. Perintah seed membuat atau memperbarui akun berdasarkan username.

Jangan commit password akun atau membagikannya melalui repository publik.

## 8. Pembagian pekerjaan kelompok

Pembagian yang telah disepakati:

| Anggota | Tanggung jawab |
|---|---|
| Leo (koordinator) | Fondasi proyek, login, master layanan dan mesin, laporan biaya mesin, integrasi, README |
| Fachreza | Order baru, cetak nota dan label, dashboard, laporan cucian belum selesai |
| Caesar | Daftar order, ubah status dan riwayat, pembayaran, laporan harian |
| Hilal (narahubung) | Master pelanggan, pengeluaran, laporan laba bulanan dan pelanggan langganan, data contoh, jadwal uji dengan pemilik |

Sebelum mulai coding, sepakati nama route, nama tabel/kolom, bentuk data antar-layer, dan aturan bisnis. Koordinator menggabungkan perubahan melalui Pull Request.

## 9. Alur kerja GitHub yang disarankan

Setelah repository GitHub dibuat dan remote sudah ditambahkan:

```powershell
git status
git add .
git commit -m "chore: add Vanessa Laundry project starter"
git push -u origin main
```

Untuk setiap fitur, buat branch dari `main`:

```powershell
git switch -c feature/nama-fitur
```

Setelah selesai:

```powershell
git add .
git commit -m "feat: implement nama fitur"
git push -u origin feature/nama-fitur
```

Lalu buat Pull Request ke `main`, minta anggota lain melakukan review, dan gabungkan setelah lolos pemeriksaan.

Sebelum commit, periksa agar `.env` tidak ikut:

```powershell
git status
git check-ignore -v .env
```

Jika `.env` pernah terlanjur di-commit, `.gitignore` saja tidak menghapusnya dari Git tracking. Hapus dari index dengan `git rm --cached .env`, lalu commit perubahan tersebut. Jika rahasia pernah terunggah, ganti kredensial/session secret terkait.

## 10. Aturan bisnis yang harus dijaga

Mengacu pada rancangan Tahap 3:

1. Status cucian berurutan: `Diterima` → `Dicuci` → `Dijemur/Disetrika` → `Siap Diambil/Diantar` → `Selesai`.
2. Perubahan status dicatat di `riwayat_status` beserta waktu dan pengguna.
3. Harga layanan disalin ke `detail_order.harga_satuan` saat order dibuat agar perubahan harga master tidak mengubah transaksi lama.
4. Sisa tagihan dihitung dari `total_tagihan` dikurangi akumulasi pembayaran; status bayar tidak perlu disimpan sebagai data terpisah.
5. Pemasukan harian dihitung berdasarkan `pembayaran.tgl_bayar`, bukan tanggal order.
6. Pengeluaran servis mesin harus dikaitkan dengan mesin.
7. Sistem memberi tanda pertimbangkan pembelian mesin baru jika total biaya servis melebihi 50% harga beli mesin (ambang awal rancangan, dapat divalidasi dengan pemilik).
8. Notifikasi WhatsApp otomatis tidak termasuk ruang lingkup rancangan.

## 11. Status implementasi dan pekerjaan lanjutan

Starter saat ini menyediakan struktur dasar server, koneksi MySQL, pembuatan akun pemilik, template login/dashboard/daftar order, stylesheet, dan migration awal.

Belum seluruh fitur F01–F20 selesai. Halaman pelanggan, layanan, mesin, pengeluaran, pembayaran, dan laporan masih berupa placeholder. Endpoint penyimpanan order dan perubahan status juga belum diaktifkan. Sebelum digunakan dengan data nyata, kelompok perlu menyelesaikan validasi input, otorisasi dan sesi login yang aman, proteksi CSRF, transaksi database, penanganan error, serta pengujian.

## 12. Catatan keamanan

- Jangan push `.env`, password, DSN berisi password, atau kredensial admin ke GitHub.
- Gunakan `.env.example` sebagai template bersama.
- Gunakan password kuat untuk akun pemilik.
- Jangan gunakan starter ini untuk operasional produksi sebelum seluruh fitur dan aspek keamanan diuji.
