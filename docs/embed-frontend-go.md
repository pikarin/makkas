# Riset: Embed Frontend ke Binary Laravel for Go (SQLite di Luar Binary)

**Tanggal riset:** 14 Desember 2026, diperbarui 17 Desember 2026 setelah kodenya dibangun
**Rujukan:** [PRD](./prd.md) · [Riset Pajak](./tax-research-coretax.md) · [ADR 0001](./adr/0001-single-binary-with-unpacked-assets.md) · [Glosarium](../GLOSSARY.md) · [README](../README.md)
**Versi yang diperiksa:** `go.laravel.com v0.3.0` (lihat `go.mod`). Framework masih **beta 0.x**. Rujukan sumber di bawah menyebut file dan nama simbol, bukan nomor baris, supaya tidak cepat basi.

Dokumen ini menjelaskan _mengapa_ binary rilis dibangun seperti sekarang. Keputusannya dicatat di ADR 0001. Cara memakainya sehari-hari ada di README.

---

## 1. Jawaban singkat

- **Bawaan framework:** views, migrasi, dan seeder sudah tertanam di binary. Folder `public/` (hasil `npm run build`) dan `storage/` **harus berada di disk**. Tidak ada opsi resmi untuk meng-embed `public/`.
- **Penyebabnya:** helper `{{vite}}` membaca manifest Vite dengan `os.ReadFile`, dan file statis disajikan dengan `os.Stat` dari disk. Keduanya tidak menerima `fs.FS`.
- **Yang dibangun, "ekstrak saat start":** `public/` di-embed ke binary rilis. Setiap kali binary dijalankan, isinya disalin ke `public/` di dalam direktori data, hanya bila hash isinya berubah. Semua fitur bawaan (helper `vite`, file statis, versi aset Inertia) tetap jalan tanpa diubah.
- **SQLite** ada di `storage/database.sqlite` di dalam direktori data, di luar binary. Karena memakai mode WAL, backup harus memperhitungkan file `-wal`/`-shm` (bagian 5).

Yang didistribusikan hanya **satu file binary rilis**. Direktori data dibuat sendiri saat pertama kali jalan: `data/` di samping binary, atau folder yang ditunjuk `MAKKAS_DATA_DIR`.

```
‹folder-pilihan-anda›/
├── makkas                   ← binary rilis, satu-satunya file yang dibagikan
└── data/                    ← direktori data, dibuat otomatis
    ├── .env                 ← dibuat sekali (APP_KEY acak), izin 0600
    ├── public/              ← salinan dari binary; diganti otomatis saat isinya berubah
    │   ├── favicon.ico
    │   ├── .unpacked-hash
    │   └── build/ (manifest.json, assets/…)
    └── storage/             ← DATA ANDA (ini yang di-backup, bersama .env)
        ├── database.sqlite (+ database.sqlite-wal, -shm)
        └── app/  framework/sessions/  logs/
```

---

## 2. Fakta terverifikasi

Semua path sumber relatif terhadap modul `go.laravel.com v0.3.0`; file `docs/*.md` adalah docs yang dibundel di modul itu.

| # | Fakta | Sumber |
|---|---|---|
| F1 | Aplikasi dikompilasi menjadi satu binary berisi migrasi, seeder, dan views. `public/` (berisi `public/build/`) dan `storage/` harus ada di direktori aplikasi. | `docs/deployment.md` |
| F2 | Views di-embed lewat `resources/resources.go` (`//go:embed views`) dan diteruskan sebagai opsi `Views`. | `resources/resources.go`, `bootstrap/app.go` di repo ini |
| F3 | Manifest dicari di `public/build/.vite/manifest.json` (Vite polos) lalu `public/build/manifest.json` (laravel-vite-plugin), dibaca dengan `os.Stat`/`os.ReadFile`. **Proyek ini menghasilkan `public/build/manifest.json`.** | `vite/vite.go`; `ls public/build` setelah `npm run build` |
| F4 | File statis disajikan dari disk (`os.Stat`) di direktori `cfg.App.PublicPath()`. | `routing/static.go` |
| F5 | Path publik selalu `BasePath/public` dan path storage selalu `BasePath/storage`. Keduanya **tidak bisa diatur sendiri-sendiri**. | `config/config.go` (`App.PublicPath`, `App.StoragePath`) |
| F6 | `app.Assets(namespace, fs.FS)` hanya tersedia untuk **package**, disajikan di `/vendor/<namespace>/`. Tidak ada padanannya di `laravel.Options`. | `docs/packages.md` |
| F7 | Helper `vite` dan versi aset Inertia _bisa_ diganti (`Options.ViewFuncs`, `inertia.Middleware{Version: …}`), tetapi itu berarti menyalin logika framework. Lihat opsi yang ditolak di ADR 0001. | `laravel.go`, `inertia/inertia.go` |
| F8 | **Root** adalah working directory, atau leluhur terdekat yang berisi `go.mod`. `.env` selalu dibaca dari root, **tidak pernah dari base path**. | `config/env.go` (`Root`), `docs/configuration.md` bagian "The base path" |
| F9 | **Base path** dibaca dari `APP_BASE_PATH` (default `.`). Nilai relatif **digabung ke root**, bukan ke working directory. | `config/config.go`, `laravel.go` (`filepath.Join(root, own.App.BasePath)`) |
| F10 | Variabel environment proses **mengalahkan** isi `.env`: `Env.Export` tidak menimpa variabel yang sudah ada. | `config/env.go` (`Export`) |
| F11 | Dijalankan dari dalam modul Go, root adalah folder modul itu: `App.Run` mengekspor `.env` folder tersebut ke environment proses, dan `key:generate` menulis ke sana. | Diamati saat membangun #2 |
| F12 | Driver SQLite: `modernc.org/sqlite` (**pure Go, tanpa cgo**). Path relatif digabung dengan base path. File DB dibuat otomatis, tetapi **foldernya tidak**. Mode **WAL** aktif. | `go.mod` framework, `db/sqlite/sqlite.go` |
| F13 | `crypt.GenerateKey(crypt.AES256CBC)` menghasilkan nilai untuk `APP_KEY`. Cipher default AES-256-CBC. | `crypt/crypt.go`, `config/config.go` |
| F14 | Server default mendengarkan di `127.0.0.1:8000` (`SERVER_HOST`, `SERVER_PORT`). Binary rilis memakai port **8765**. | `config/config.go`; `internal/datadir/env.go` |
| F15 | Default framework untuk `SESSION_DRIVER` adalah `cookie` dan untuk `CACHE_STORE` adalah `memory`. Proyek ini memakai `database` untuk keduanya. | `config/config.go`; `.env.example` |
| F16 | `migrate --force` berjalan tanpa konfirmasi di production (`docs/deployment.md`). Teks bantuannya juga menyebut "create a missing database"; untuk SQLite, file database dibuat oleh driver (F12). | `docs/deployment.md`, `makkas help migrate`, `docs/migrations.md` |
| F17 | Binary tanpa argumen hanya menjalankan server HTTP dan _ticks_ dalam proses. **Tidak ada** queue worker atau scheduler. Karena itu `QUEUE_CONNECTION=sync`. | `docs/deployment.md` bagian "Queue workers and the scheduler" |
| F18 | `//go:embed build` melewati folder berawalan titik (mis. `build/.vite/`). `all:build` menyertakannya. Manifest proyek ini tidak di folder titik, tetapi `all:` tetap dipakai supaya aman bila letak manifest berubah. | Diuji langsung (Go 1.24); `public/embed_desktop.go` |
| F19 | `//go:embed` atas folder kosong gagal dikompilasi ("contains no embeddable files"). | Diuji langsung (Go 1.24) |

---

## 3. Cara kerja yang dibangun

1. `npm run build` menulis `public/build/`.
2. `go build -tags desktop` meng-embed `public/build` + `favicon.ico` ke binary rilis.
3. Saat binary dijalankan, `prepare()` berjalan sebelum `laravel.Run`:
   - tentukan direktori data: `MAKKAS_DATA_DIR`, atau `data/` di samping binary (lokasi binary, bukan working directory);
   - buat folder `storage/...` di dalamnya;
   - salin `public/` dari embed ke direktori data, **hanya bila hash isinya berbeda** dari salinan terakhir;
   - buat `.env` sekali, dengan `APP_KEY` acak;
   - `chdir` ke direktori data;
   - baca `.env` direktori data (`config.ReadEnv`), pasang sebagai `Options.Env`, lalu ekspor ke environment proses;
   - set base path ke direktori data lewat `Options.Configure` (path absolut, jadi tidak bergantung pada root);
   - bila dijalankan tanpa argumen, jalankan `migrate --force` **di dalam proses yang sama** (`app.Call`).
4. Laravel berjalan normal. Helper `vite`, file statis, dan versi Inertia semuanya membaca `public/` di direktori data dengan kode bawaan.

Tiga hook framework yang dipakai: `Options.Env`, `Options.Configure`, dan `app.Call`. Tidak ada subproses untuk migrasi dan tidak ada parser `.env` buatan sendiri.

> **Kenapa `.env` diekspor ke environment proses?** `.env` dibaca dari root, bukan dari base path (F8). Kalau binary dijalankan dari dalam folder repo, root adalah folder repo, dan framework akan mengekspor `.env` repo (yang `APP_DEBUG=true`) (F11). `prepare()` mengekspor `.env` direktori data lebih dulu, dan variabel yang sudah ada tidak ditimpa (F10), sehingga nilai dari direktori data yang menang.

> **Kenapa bukan `APP_BASE_PATH=data`?** Nilai relatif digabung ke root (F9), dan root bisa berupa folder repo bila ada `go.mod` di atasnya. Base path diset sebagai path absolut di `Options.Configure` supaya hasilnya sama dari mana pun binary dijalankan.

Build tag `desktop` memastikan `laravel dev` dan `go test` tetap berjalan seperti biasa tanpa perlu `public/build`.

### File yang terlibat

Kodenya tidak disalin ke sini; buka file aslinya.

| File | Isi |
|---|---|
| `public/embed_desktop.go` | `//go:embed all:build favicon.ico` (tag `desktop`). Harus di folder `public/` karena `//go:embed` tidak bisa menunjuk folder induk. |
| `internal/datadir/datadir.go` | `Locate` (menentukan direktori data) dan `Prepare` (storage, unpack, `.env`). |
| `internal/datadir/unpack.go` | `Unpack`: salin embed ke disk bila hash berubah; salinan lama diganti utuh supaya aset lama tidak tertinggal. |
| `internal/datadir/env.go` | `CreateEnv`: isi `.env` rilis, ditulis sekali, tidak pernah menimpa. |
| `prepare_desktop.go` | `prepare()` untuk binary rilis (langkah 3 di atas). |
| `prepare_dev.go` | `prepare()` kosong untuk development dan tes. |
| `main.go` | Memanggil `prepare(&options)` sebelum `laravel.Run(options)`. |
| `scripts/build.sh` | Build frontend lalu binary rilis ke `dist/makkas` (saat ini hanya macOS arm64). |
| `scripts/smoke.sh` | Build, jalankan dari folder kosong di luar repo, lalu periksa hasilnya. |

`internal/datadir` tidak mengimpor `go.laravel.com` dan diuji dengan tes Go biasa di folder yang sama.

> Efek samping `public/embed_desktop.go`: saat `laravel dev`, file ini bisa diakses di `/embed_desktop.go`. Tidak berbahaya karena hanya kode sumber, dan tidak ada di binary rilis karena yang di-embed hanya `build/` dan `favicon.ico`.

### Isi `.env` rilis

Ditulis oleh `CreateEnv` (`internal/datadir/env.go`): `APP_NAME`, `APP_ENV=production`, `APP_DEBUG=false`, `APP_KEY`, `APP_URL=http://127.0.0.1:8765`, `SERVER_HOST=127.0.0.1`, `SERVER_PORT=8765`, `DATABASE_URL=sqlite:storage/database.sqlite`, `SESSION_DRIVER=database`, `CACHE_STORE=database`, `QUEUE_CONNECTION=sync`.

### Build dan verifikasi

```bash
scripts/build.sh   # npm ci, npm run build, lalu go build -tags desktop → dist/makkas
scripts/smoke.sh   # build + uji asap
```

Urutan frontend dulu baru Go itu wajib: embed mengambil isi `public/build` saat kompilasi. Driver SQLite pure Go, jadi build lintas OS tidak butuh C toolchain; target selain macOS arm64 belum ditambahkan ke script.

`scripts/smoke.sh` menggantikan checklist manual. Ia menjalankan binary rilis dari folder kosong di luar repo dan memeriksa: `GET /up` berhasil, satu aset dari manifest tersaji di `/build/…`, server hanya mendengarkan di `127.0.0.1`, `data/.env` berizin `600`, dan `data/storage/database.sqlite` ada. CI menjalankannya di setiap pull request.

---

## 4. Opsi yang ditolak

Opsi "sajikan dari memori" (tanpa menulis aset ke disk), meletakkan `public/` dan `storage/` di samping binary, perintah `install` terpisah, dan direktori pengguna OS sebagai lokasi data semuanya dicatat beserta alasan penolakannya di [ADR 0001](./adr/0001-single-binary-with-unpacked-assets.md). Kode contoh untuk opsi "dari memori" sudah dihapus dari dokumen ini.

Jangka panjang, cara terbersih adalah opsi resmi semacam `Options.Public fs.FS` di framework. Belum ditemukan rencana upstream untuk itu (bagian 7).

---

## 5. SQLite di luar binary — detail penting

- **Lokasi:** `DATABASE_URL=sqlite:storage/database.sqlite` digabung dengan base path menjadi `<direktori data>/storage/database.sqlite` (F12).
- **Folder harus sudah ada:** driver membuat file, tetapi tidak membuat foldernya. `datadir.Prepare` menangani ini.
- **Mode WAL = 3 file:** `database.sqlite`, `database.sqlite-wal`, `database.sqlite-shm`. Menyalin `database.sqlite` saja saat aplikasi berjalan **bisa kehilangan transaksi terbaru**.
  - Backup manual yang aman: **tutup aplikasi dulu**, lalu salin seluruh folder `storage/` dan file `.env`.
  - Backup dari dalam aplikasi (sesuai PRD, belum dibangun): jalankan `VACUUM INTO '<file-tujuan>'` lewat koneksi DB. Hasilnya satu file utuh yang konsisten walau aplikasi sedang jalan. Setelah itu, enkripsi file tersebut dengan passphrase. SQL mentah bisa dijalankan dengan `db.Exec`, `db.Unprepared`, atau `db.From(ctx).Pool()`.
- **Yang di-backup = `storage/` + `.env` di direktori data.** `APP_KEY` di `.env` dibutuhkan untuk membuka cookie/sesi dan data yang dienkripsi framework. `public/` tidak perlu di-backup.
- **Enkripsi saat tersimpan:** file SQLite tidak terenkripsi. Andalkan enkripsi disk OS (FileVault/BitLocker/LUKS) dan backup terenkripsi sesuai PRD.
- **Izin akses:** `datadir.Prepare` membuat folder storage `0700` dan `.env` `0600`. Di Windows, izin ini kurang berarti, jadi andalkan akun pengguna Windows.

---

## 6. Gotchas

| # | Jebakan | Gejala | Pencegahan |
|---|---|---|---|
| 1 | Manifest Vite pindah ke `build/.vite/` dan embed tanpa `all:` | Halaman kosong, manifest tidak ditemukan | `all:build` sudah dipakai (F18); `scripts/smoke.sh` memeriksa kedua lokasi |
| 2 | `go build` sebelum `npm run build` | Gagal kompilasi (folder kosong, F19) atau aset lama ikut ter-embed | Selalu lewat `scripts/build.sh` |
| 3 | `.env` repo terbaca saat binary rilis jalan di dalam repo | `APP_DEBUG=true` di binary rilis | `.env` direktori data diekspor lebih dulu (sudah di `prepare_desktop.go`) |
| 4 | Working directory saat klik dua kali | Direktori data dibuat di folder home | `datadir.Locate` memakai lokasi binary, bukan working directory |
| 5 | `SERVER_HOST=0.0.0.0` | Data pajak bisa diakses perangkat lain di jaringan | Biarkan `127.0.0.1` |
| 6 | Port 8765 sudah dipakai aplikasi lain | Gagal start | Ubah `SERVER_PORT` (dan `APP_URL`) di `.env` direktori data |
| 7 | Inertia SSR diaktifkan | Butuh Node saat runtime | Jangan pakai SSR |
| 8 | Binary diletakkan di folder read-only (mis. Program Files) | Gagal membuat `data/` | Simpan di folder milik pengguna, atau set `MAKKAS_DATA_DIR` |
| 9 | macOS Gatekeeper / Windows SmartScreen | Binary tanpa tanda tangan diblokir | Izinkan manual sekali, atau tanda tangani binary (pasca-MVP) |
| 10 | Menyalin DB saat aplikasi jalan | Backup tidak lengkap (WAL) | Tutup aplikasi dulu, atau `VACUUM INTO` |
| 11 | `APP_KEY` hilang (`.env` terhapus) | `.env` baru dibuat dengan kunci baru; data yang dienkripsi framework tak terbaca | Backup `.env` bersama `storage/` |
| 12 | Mengandalkan queue atau scheduler di binary rilis | Job tertunda atau tugas terjadwal tidak pernah jalan | `QUEUE_CONNECTION=sync` (F17); queue sungguhan butuh proses worker terpisah |

---

## 7. Status verifikasi

Sudah terjawab sejak riset awal:

| Hal | Hasil |
|---|---|
| Kode dikompilasi bersama framework asli | Selesai di #2; `scripts/smoke.sh` lulus di CI. |
| Flag `migrate --force` | Resmi (F16). |
| Binary tanpa argumen menjalankan queue worker/scheduler? | Tidak (F17). |
| Cara menjalankan SQL mentah | `db.Exec`, `db.Unprepared`, atau `db.From(ctx).Pool()` (`db/context.go`, `db/db.go`). |
| Rencana upstream untuk embed `public/` | Tidak ditemukan. Issues dimatikan di `laravel/go-framework` dan `laravel/go`, jadi usulan hanya bisa berupa pull request. |
| Nilai session/cache driver | `database` untuk keduanya; default framework berbeda (F15). |

Masih **belum terverifikasi**:

| Hal | Cara memastikan |
|---|---|
| Apakah `VACUUM INTO ?` dengan nama file sebagai parameter terikat berfungsi di driver modernc | Tulis tes di `tests/feature` yang memanggil `db.Exec(ctx, "VACUUM INTO ?", path)` lalu membuka file hasilnya. Bila gagal, susun nama file ke dalam SQL dengan kutip yang di-escape. |
| Binary rilis di Windows dan Linux | Tambahkan target `GOOS` ke `scripts/build.sh`, lalu jalankan langkah `scripts/smoke.sh` di OS tersebut (script saat ini memakai `stat` BSD dan `lsof`). |

---

## Rujukan

**Resmi (Laravel):**
- Deployment: https://laravel.com/go/docs/deployment
- Configuration: https://laravel.com/go/docs/configuration
- Vite: https://laravel.com/go/docs/vite
- Inertia: https://laravel.com/go/docs/inertia
- Package Development (Assets): https://laravel.com/go/docs/packages
- Kode sumber: https://github.com/laravel/go-framework, https://github.com/laravel/go

Versi Markdown docs yang cocok dengan versi terpasang ada di dalam modul: `go list -m -f '{{.Dir}}' go.laravel.com`, folder `docs/`.
