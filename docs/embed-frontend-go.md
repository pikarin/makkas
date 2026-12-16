# Riset: Embed Frontend ke Binary Laravel for Go (SQLite di Luar Binary)

**Tanggal riset:** 14 Desember 2026
**Rujukan:** [PRD](./prd.md) · [Riset Pajak](./tax-research-coretax.md) · [Runbook](./runbook-build.md)
**Nama aplikasi:** di seluruh dokumen ini, `‹nama-app›` berarti nama yang Anda pilih sendiri: nama folder dari `laravel new ‹nama-app› --go` dan nama file binary (huruf kecil, angka, tanda hubung). Nama itu cukup ditulis **di satu tempat**, yaitu variabel `APP` di script build (bagian 3). Script yang sama juga meneruskannya ke `APP_NAME` lewat `-ldflags`.
**Versi yang diperiksa:** skeleton `github.com/laravel/go` (go.mod: `go.laravel.com v0.3.0`) dan framework `github.com/laravel/go-framework` commit `30fc230` (13 Des 2026). Framework masih **beta 0.x**, jadi nomor baris di bawah bisa bergeser.

---

## 1. Jawaban singkat

- **Bawaan framework:** views, migrasi, dan seeder sudah tertanam di binary. Folder `public/` (hasil `npm run build`) dan `storage/` **harus berada di samping binary**. Tidak ada opsi resmi untuk meng-embed `public/`.
- **Penyebabnya:** helper `{{vite}}` membaca manifest Vite dengan `os.ReadFile`, dan file statis disajikan dengan `os.Stat` dari disk. Keduanya tidak menerima `fs.FS`.
- **Solusi yang direkomendasikan, Opsi A "ekstrak saat start":** `public/` di-embed ke binary. Saat binary dijalankan, isinya disalin ke `data/public/` di samping binary, hanya bila versinya berubah. Semua fitur bawaan (helper `vite`, file statis, versi aset Inertia) tetap jalan tanpa diubah.
- **Alternatif, Opsi B "sajikan dari memori":** tidak ada aset yang ditulis ke disk, tetapi helper `vite` dan versi Inertia harus diganti dengan kode sendiri.
- **SQLite** ada di `data/storage/database.sqlite`, di luar binary. Karena memakai mode WAL, backup harus memperhitungkan file `-wal`/`-shm` (bagian 6).

Hasil akhir yang didistribusikan hanya **satu file binary**. Folder `data/` dibuat sendiri saat pertama kali jalan.

```
‹folder-pilihan-anda›/
├── ‹nama-app›               ← satu-satunya file yang dibagikan/di-backup sebagai "aplikasi"
└── data/                    ← dibuat otomatis
    ├── .env                 ← dibuat sekali (APP_KEY acak), izin 0600
    ├── public/              ← salinan dari binary; ditimpa otomatis saat versi berubah
    │   ├── favicon.ico
    │   └── build/ (.vite/manifest.json, assets/…)
    └── storage/             ← DATA ANDA (ini yang di-backup)
        ├── database.sqlite (+ database.sqlite-wal, -shm)
        ├── app/  framework/sessions/  logs/
```

---

## 2. Fakta terverifikasi

| # | Fakta | Sumber |
|---|---|---|
| F1 | Aplikasi dikompilasi menjadi satu binary "with your migrations, seeders, and views built in". `public/` (berisi `public/build/`) dan `storage/` harus diletakkan di samping binary. | Docs: laravel.com/go/docs/deployment |
| F2 | Views di-embed lewat `resources/resources.go` (`//go:embed views`) dan diteruskan sebagai opsi `Views`. | Skeleton `resources/resources.go`, `bootstrap/app.go` |
| F3 | Manifest dibaca dari `public/build/.vite/manifest.json` atau `public/build/manifest.json` memakai `os.Stat`/`os.ReadFile`. | `vite/vite.go` (manifestPath ±L122–131, `load()` L297) |
| F4 | File statis disajikan dari disk (`os.Stat` + `web.File`) di direktori `cfg.App.PublicPath()`. | `routing/static.go`, `router.go` L68 |
| F5 | Urutan dispatch: **route terdaftar → file statis disk → aset package (`/vendor/…`) → fallback**. | `routing/table.go` ±L355–378 |
| F6 | `app.Assets(namespace, fs.FS)` hanya tersedia untuk **package**, disajikan di `/vendor/<namespace>/`. Tidak ada padanannya di `laravel.Options`. | Docs: laravel.com/go/docs/packages |
| F7 | `Options.ViewFuncs`: "A function with the same name as a built-in or package function replaces it". Artinya `vite` bisa diganti. | `laravel.go` L148 |
| F8 | Versi aset Inertia default = hash manifest dari disk. Bisa diganti lewat `inertia.Middleware{Version: …}`. | `inertia/inertia.go` L203–211 |
| F9 | `BasePath` dibaca dari `APP_BASE_PATH` (default `.`). `.env` dicari dari working directory, naik ke atas sampai ketemu `go.mod`. Variabel environment proses **mengalahkan** isi `.env`. | `config/config.go` L307, `config/env.go` `Root()` L113, docs configuration |
| F10 | Driver SQLite: `modernc.org/sqlite` (**pure Go, tanpa cgo**). Path relatif digabung dengan `BasePath`. File DB dibuat otomatis, tetapi **foldernya tidak**. Mode **WAL** aktif. | `go.mod` framework, `db/sqlite/sqlite.go` L44–74 |
| F11 | `crypt.GenerateKey(crypt.AES256CBC)` menghasilkan string `base64:…` untuk `APP_KEY`. Cipher default AES-256-CBC. | `crypt/crypt.go` L226, `config/config.go` L305 |
| F12 | `route.Handle("GET /pola/{path...}", http.Handler)` memasang handler standar. Wildcard `{path...}` didukung. | `routing/router.go` L153, docs handlers |
| F13 | Server default mendengarkan di `127.0.0.1:8000` (`SERVER_HOST`, `SERVER_PORT`). | Docs deployment |
| F14 | **`//go:embed build` TIDAK menyertakan `build/.vite/manifest.json`**, karena folder berawalan titik dilewati. Harus pakai `//go:embed all:build`. | Diuji langsung (Go 1.24) |
| F15 | `//go:embed` atas folder kosong gagal dikompilasi ("contains no embeddable files"). | Diuji langsung (Go 1.24) |

---

## 3. Opsi A — Ekstrak saat start (REKOMENDASI)

### Cara kerja

1. `npm run build` menulis `public/build/`.
2. `go build -tags desktop` meng-embed `public/build` + `favicon.ico` ke binary.
3. Saat binary dijalankan, sebelum `laravel.Run`:
   - buat `data/storage/...`;
   - salin `public/` dari embed ke `data/public/`, **hanya bila hash-nya berbeda** dari salinan terakhir;
   - buat `data/.env` sekali, dengan `APP_KEY` acak;
   - pasang isinya sebagai environment proses;
   - set `APP_BASE_PATH=data`, lalu `chdir` ke `data/`.
4. Laravel berjalan normal. Helper `vite`, file statis, dan versi Inertia semuanya membaca `data/public/` dengan kode bawaan.

Build tag `desktop` memastikan `laravel dev` dan `go test` tetap berjalan seperti biasa tanpa perlu `public/build`.

### File 1 — `public/embed_desktop.go`

```go
//go:build desktop

// Package public meng-embed hasil `npm run build` untuk build desktop.
package public

import "embed"

// Files berakar di public/: build/ (termasuk build/.vite/manifest.json) dan favicon.ico.
// "all:" wajib, karena tanpa itu folder .vite (berisi manifest) ikut dilewati.
//
//go:embed all:build favicon.ico
var Files embed.FS
```

> File Go ini harus berada di folder `public/` karena `//go:embed` tidak bisa menunjuk folder induk (`../`). Efek sampingnya, saat `laravel dev` file ini bisa diakses di `/embed_desktop.go`. Itu tidak berbahaya karena hanya kode sumber, dan tidak ada di build desktop karena `data/public/` hanya berisi hasil ekstrak.

### File 2 — `internal/desktop/extract.go` (sudah diuji)

```go
// Package desktop menyiapkan folder data di samping binary sebelum Laravel jalan.
package desktop

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

const marker = ".embedded-hash"

// Extract menyalin seluruh isi src ke dst, tetapi hanya bila isi embed berbeda
// dari salinan terakhir (dibandingkan lewat hash yang disimpan di dst/.embedded-hash).
// Salinan lama dihapus lebih dulu supaya file hasil build lama tidak tertinggal.
func Extract(src fs.FS, dst string) error {
	sum, err := hashFS(src)
	if err != nil {
		return err
	}
	if old, err := os.ReadFile(filepath.Join(dst, marker)); err == nil && string(old) == sum {
		return nil
	}

	tmp := dst + ".tmp"
	if err := os.RemoveAll(tmp); err != nil {
		return err
	}
	err = fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(tmp, filepath.FromSlash(p))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := fs.ReadFile(src, p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmp, marker), []byte(sum), 0o644); err != nil {
		return err
	}
	if err := os.RemoveAll(dst); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return os.Rename(tmp, dst)
}

func hashFS(src fs.FS) (string, error) {
	h := sha256.New()
	err := fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		f, err := src.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		io.WriteString(h, p+"\x00")
		_, err = io.Copy(h, f)
		return err
	})
	return hex.EncodeToString(h.Sum(nil)), err
}
```

### File 3 — `internal/desktop/prepare.go` (sudah diuji)

```go
package desktop

import (
	"bufio"
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Prepare menyiapkan dataDir untuk aplikasi bernama appName: folder storage, salinan public/ dari embed, dan .env
// (dibuat sekali dengan APP_KEY baru). Isi .env lalu dipasang sebagai environment
// proses, yang oleh Laravel didahulukan di atas file .env mana pun yang ia temukan.
// Terakhir, working directory dipindah ke dataDir.
func Prepare(dataDir, appName string, public fs.FS, newKey func() string) error {
	for _, dir := range []string{"storage/app/private", "storage/app/public", "storage/framework/sessions", "storage/logs"} {
		if err := os.MkdirAll(filepath.Join(dataDir, dir), 0o700); err != nil {
			return err
		}
	}
	if err := Extract(public, filepath.Join(dataDir, "public")); err != nil {
		return fmt.Errorf("ekstrak public: %w", err)
	}

	envPath := filepath.Join(dataDir, ".env")
	if _, err := os.Stat(envPath); os.IsNotExist(err) {
		env := strings.Join([]string{
			"APP_NAME=\"" + appName + "\"",
			"APP_ENV=production",
			"APP_DEBUG=false",
			"APP_KEY=" + newKey(),
			"APP_URL=http://127.0.0.1:8000",
			"SERVER_HOST=127.0.0.1",
			"SERVER_PORT=8000",
			"DATABASE_URL=sqlite:storage/database.sqlite",
			"",
		}, "\n")
		if err := os.WriteFile(envPath, []byte(env), 0o600); err != nil {
			return err
		}
	}
	raw, err := os.ReadFile(envPath)
	if err != nil {
		return err
	}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		name = strings.TrimSpace(name)
		if _, set := os.LookupEnv(name); set {
			continue // variabel yang sengaja diset dari luar tetap menang
		}
		if err := os.Setenv(name, strings.Trim(strings.TrimSpace(value), `"`)); err != nil {
			return err
		}
	}
	if err := os.Setenv("APP_BASE_PATH", dataDir); err != nil {
		return err
	}
	return os.Chdir(dataDir)
}
```

> Kenapa `.env` dipasang ke environment proses? `Root()` mencari `.env` dengan naik ke atas sampai menemukan `go.mod` (F9). Kalau binary dijalankan dari dalam folder repo, Laravel akan membaca `.env` repo (yang `APP_DEBUG=true`). Karena variabel proses selalu menang, nilai dari `data/.env` tetap yang dipakai.

### File 4 — `prepare_desktop.go` dan `prepare_dev.go` (di root modul, package `main`)

```go
//go:build desktop

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"go.laravel.com/crypt"

	"app/internal/desktop"
	"app/public"
)

// appName diisi saat build: go build -ldflags "-X main.appName=‹nama-app›" (lihat script build).
var appName = "Laravel"

func prepare() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return err
	}
	// Pakai lokasi binary, bukan working directory: saat diklik dua kali,
	// working directory biasanya folder home pengguna.
	data := filepath.Join(filepath.Dir(exe), "data")
	if err := desktop.Prepare(data, appName, public.Files, func() string {
		return crypt.GenerateKey(crypt.AES256CBC)
	}); err != nil {
		return err
	}

	// Tanpa argumen = menjalankan server. Jalankan migrasi dulu di subproses
	// (subproses memanggil prepare() lagi; ekstrak & .env sudah ada, jadi cepat).
	if len(os.Args) == 1 {
		cmd := exec.Command(exe, "migrate", "--force")
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	return nil
}
```

```go
//go:build !desktop

package main

// Saat development (laravel dev / go test) tidak ada persiapan khusus.
func prepare() error { return nil }
```

### File 5 — `main.go` (ubah dari skeleton)

```go
package main

import (
	"fmt"
	"os"

	laravel "go.laravel.com"

	"app/bootstrap"
)

func main() {
	if err := prepare(); err != nil {
		fmt.Fprintln(os.Stderr, "gagal menyiapkan folder data:", err)
		os.Exit(1)
	}
	laravel.Run(bootstrap.Options())
}
```

### File 6 — `bootstrap/app.go`: ganti driver ke SQLite

Sesuai docs database: ganti `postgres.Driver` dengan `sqlite.Driver` dan import `go.laravel.com/db/sqlite`. `DATABASE_URL` sudah diisi oleh `prepare()` (`sqlite:storage/database.sqlite`, relatif terhadap `APP_BASE_PATH`). Untuk development, isi juga `.env` repo dengan `DATABASE_URL=sqlite:storage/database.sqlite`.

### Build

Simpan sebagai `scripts/build-desktop.sh`. Nama aplikasi **hanya** ditulis di baris `APP=`:

```bash
#!/usr/bin/env bash
set -euo pipefail

APP="${APP:-nama-app-anda}"   # ← ganti sekali di sini, atau: APP=nama-lain ./scripts/build-desktop.sh
LDFLAGS="-s -w -X main.appName=${APP}"

# urutan WAJIB: frontend dulu, baru Go (embed mengambil snapshot saat kompilasi)
npm ci && npm run build

go build -tags desktop -trimpath -ldflags="${LDFLAGS}" -o "dist/${APP}" .

# lintas OS (driver SQLite pure Go → tidak perlu C toolchain); hapus yang tidak perlu
GOOS=windows GOARCH=amd64 go build -tags desktop -trimpath -ldflags="${LDFLAGS}" -o "dist/${APP}.exe" .
GOOS=darwin  GOARCH=arm64 go build -tags desktop -trimpath -ldflags="${LDFLAGS}" -o "dist/${APP}-mac" .
```

Nama binary boleh diganti kapan saja. Folder `data/` selalu dibuat di samping binary, apa pun namanya. Kalau binary di-rename, data lama tetap terbaca selama binary tetap berada di folder yang sama.

### Checklist verifikasi manual (wajib, karena kode belum dikompilasi bersama framework asli)

1. Salin binary ke folder kosong **di luar repo**, lalu jalankan.
   → Folder `data/` muncul berisi `.env`, `public/build/.vite/manifest.json`, dan `storage/database.sqlite`.
2. Buka `http://127.0.0.1:8000`.
   → Halaman tampil. Di DevTools → Network, file `/build/assets/*.js` dan `*.css` statusnya 200.
3. Hapus `data/public/`, lalu jalankan ulang.
   → Folder terbentuk lagi dan halaman tetap tampil.
4. Ubah sedikit tampilan, build ulang binary, lalu jalankan.
   → File aset lama di `data/public/build/assets/` hilang, diganti yang baru.
5. Cabut koneksi internet.
   → Aplikasi tetap jalan normal.
6. Coba akses dari HP di jaringan yang sama ke `http://<IP-laptop>:8000`.
   → **Harus gagal** karena server hanya mendengarkan `127.0.0.1`.
7. Jalankan binary dari dalam folder repo.
   → `APP_DEBUG` tetap `false` (cek: halaman error tidak menampilkan stack trace).

---

## 4. Opsi B — Sajikan dari memori (alternatif)

Tidak ada aset yang ditulis ke disk. Konsekuensinya, tiga perilaku bawaan harus diganti:

1. **Sajikan `/build/*` dari embed.** Daftarkan route hanya di build desktop. Route dicocokkan **sebelum** file statis (F5).
   ```go
   //go:build desktop
   // routes/assets_desktop.go
   sub, _ := fs.Sub(public.Files, "build")
   files := http.StripPrefix("/build/", http.FileServerFS(sub))
   route.Handle("GET /build/{path...}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
       w.Header().Set("Cache-Control", "public, max-age=31536000, immutable") // nama file Vite sudah ber-hash
       files.ServeHTTP(w, r)
   }))
   ```
2. **Ganti helper `vite`** lewat `Options.ViewFuncs` (F7) dengan package `embedvite` (lampiran; sudah diuji, dan urutan tagnya sama dengan `vite.Tags` bawaan):
   ```go
   ViewFuncs: func(ctx context.Context) template.FuncMap {
       return template.FuncMap{
           "vite": func(entries ...string) (template.HTML, error) {
               return manifest.Tags(vite.CSPNonce(ctx), entries...) // baca ctx DI DALAM fungsi
           },
       }
   },
   ```
3. **Versi aset Inertia:** `inertia.Middleware{..., Version: func(*web.Request) string { return manifest.Hash }}` (F8).

Kalau memakai `viteAsset` (gambar via Vite), helper itu juga perlu diganti. `viteReactRefresh` aman, karena ia hanya aktif bila file `public/hot` ada.

---

## 5. Perbandingan & rekomendasi

| Aspek | Opsi A: ekstrak saat start | Opsi B: dari memori |
|---|---|---|
| Distribusi | 1 file | 1 file |
| Menulis aset ke disk | Ya (`data/public`, ±beberapa MB, hanya bila berubah) | Tidak |
| Bergantung pada perilaku internal framework | Rendah: hanya `APP_BASE_PATH` dan susunan `public/` yang terdokumentasi | Sedang: meniru logika manifest/tag, mengganti 2 helper + versi Inertia |
| Risiko rusak saat framework beta di-upgrade | Rendah | Lebih tinggi: format tag/manifest bisa berubah |
| Jumlah kode tambahan | ±150 baris (2 file teruji + 3 file kecil) | ±200 baris + override di bootstrap |
| Bisa diubah tanpa build ulang | Tidak (salinan ditimpa saat versi berubah) | Tidak |

**Rekomendasi: Opsi A.** Framework masih beta, jadi semakin sedikit bagian internal yang ditiru, semakin aman. Opsi A hanya memakai mekanisme yang terdokumentasi (`APP_BASE_PATH`, `public/`, `storage/`). Folder `data/` juga memang sudah dibutuhkan untuk SQLite, sehingga `data/public` tidak menambah kerumitan berarti.

Jangka panjang, cara terbersih adalah opsi resmi semacam `Options.Public fs.FS` di framework. **Belum diketahui** apakah sudah ada issue atau rencananya; pencarian issue GitHub tidak bisa dilakukan dari sesi ini. Layak diajukan di `github.com/laravel/go-framework`.

---

## 6. SQLite di luar binary — detail penting

- **Lokasi:** `DATABASE_URL=sqlite:storage/database.sqlite` digabung dengan `APP_BASE_PATH` menjadi `data/storage/database.sqlite` (F10).
- **Folder harus sudah ada:** driver membuat file, tetapi tidak membuat foldernya. `Prepare()` sudah menangani ini.
- **Mode WAL = 3 file:** `database.sqlite`, `database.sqlite-wal`, `database.sqlite-shm`. Menyalin `database.sqlite` saja saat aplikasi berjalan **bisa kehilangan transaksi terbaru**.
  - Backup manual yang aman: **tutup aplikasi dulu**, lalu salin seluruh folder `data/storage/`.
  - Backup dari dalam aplikasi (sesuai PRD): jalankan `VACUUM INTO '<file-tujuan>'` lewat koneksi DB. Hasilnya satu file utuh yang konsisten walau aplikasi sedang jalan. Setelah itu, enkripsi file tersebut dengan passphrase. (Cara menjalankan SQL mentah di API DB Laravel for Go perlu dicek di docs database.)
- **Yang di-backup = `data/storage/` + `data/.env`.** `APP_KEY` di `.env` dibutuhkan untuk membuka cookie/sesi dan data yang dienkripsi framework. `data/public/` tidak perlu di-backup.
- **Enkripsi saat tersimpan:** file SQLite tidak terenkripsi. Andalkan enkripsi disk OS (FileVault/BitLocker/LUKS) dan backup terenkripsi sesuai PRD.
- **Izin akses:** `Prepare()` membuat folder `0700` dan `.env` `0600`. Di Windows, izin ini kurang berarti, jadi andalkan akun pengguna Windows.

---

## 7. Gotchas

| # | Jebakan | Gejala | Pencegahan |
|---|---|---|---|
| 1 | `//go:embed build` tanpa `all:` | Halaman kosong, log `ErrNoManifest` | Selalu `all:build` (F14) |
| 2 | `go build` sebelum `npm run build` | Gagal kompilasi (folder kosong, F15) atau aset lama ikut ter-embed | Script build tunggal, frontend dulu |
| 3 | `.env` repo terbaca saat binary jalan di dalam repo | `APP_DEBUG=true` di produksi | Variabel dari `data/.env` dipasang ke environment proses (sudah di `Prepare`) |
| 4 | Working directory saat klik dua kali | `data/` dibuat di folder home | Pakai `os.Executable()` (sudah di `prepare_desktop.go`) |
| 5 | `SERVER_HOST=0.0.0.0` | Data pajak bisa diakses perangkat lain di jaringan | Biarkan `127.0.0.1` (F13) |
| 6 | Port 8000 sudah dipakai aplikasi lain | Gagal start | Ubah `SERVER_PORT` di `data/.env` |
| 7 | Inertia SSR diaktifkan | Butuh Node saat runtime | Jangan pakai SSR |
| 8 | Binary diletakkan di folder read-only (mis. Program Files) | Gagal membuat `data/` | Simpan di folder milik pengguna |
| 9 | macOS Gatekeeper / Windows SmartScreen | Binary tanpa tanda tangan diblokir | Izinkan manual sekali, atau tanda tangani binary (pasca-MVP) |
| 10 | Menyalin DB saat aplikasi jalan | Backup tidak lengkap (WAL) | Tutup aplikasi dulu, atau `VACUUM INTO` |
| 11 | `APP_KEY` hilang (`.env` terhapus) | `.env` baru dibuat dengan kunci baru; data yang dienkripsi framework tak terbaca | Backup `data/.env` bersama `storage/` |

---

## 8. Belum terverifikasi

| Hal | Status | Cara memastikan |
|---|---|---|
| Kode Opsi A/B dikompilasi bersama framework asli | **Belum**: Go 1.27 tidak bisa diunduh di lingkungan riset. Helper `extract`, `prepare`, `embedvite` sudah diuji dengan Go 1.24 tanpa framework. | Jalankan checklist bagian 3 |
| Flag `migrate --force` | Hanya dari sumber sekunder (Flavio Copes) | `./‹nama-app› migrate --help` |
| Apakah `./app` tanpa argumen juga menjalankan queue worker/scheduler | Tidak dicek | Uji. Aplikasi ini tidak butuh queue. |
| Cara menjalankan `VACUUM INTO` lewat API DB framework | Tidak dicek | Docs database / `db` package |
| Issue/rencana upstream untuk embed `public/` | Tidak bisa dicari dari sesi ini | Cek issue tracker `laravel/go-framework` |
| Nilai `.env` lain (session/cache driver) untuk SQLite | Skeleton default `SESSION_DRIVER=database`, `CACHE_STORE=database`, cocok dengan SQLite | Cocokkan dengan `.env.example` versi Anda |

---

## 9. Prompt untuk agen (Fase 6 runbook)

```
Terapkan Opsi A dari docs/embed-frontend-go.md pada repo ini (Laravel for Go).
1. Buat public/embed_desktop.go, internal/desktop/extract.go, internal/desktop/prepare.go (beserta tesnya),
   prepare_desktop.go, prepare_dev.go, ubah main.go, ganti driver ke SQLite di bootstrap/app.go.
2. Tambah scripts/build-desktop.sh persis seperti bagian "Build" (nama aplikasi hanya di variabel APP, diteruskan via -ldflags "-X main.appName=$APP").
3. Pastikan `go test ./...` (tanpa tag) dan `go vet -tags desktop ./...` lulus.
4. Jangan ubah perilaku `laravel dev`. Jangan aktifkan SSR. SERVER_HOST tetap 127.0.0.1.
Laporkan bagian yang tidak cocok dengan API framework versi go.mod (baca docs Markdown yang dibundel di modul go.laravel.com).
```

---

## Rujukan

**Resmi (Laravel):**
- Deployment: https://laravel.com/go/docs/deployment
- Directory Structure: https://laravel.com/go/docs/structure
- Views (deploying & embedding): https://laravel.com/go/docs/views#reloading-and-deploying-views
- Vite: https://laravel.com/go/docs/vite
- Inertia: https://laravel.com/go/docs/inertia
- Configuration: https://laravel.com/go/docs/configuration
- Package Development (Assets): https://laravel.com/go/docs/packages
- Handlers: https://laravel.com/go/docs/handlers
- Kode sumber: https://github.com/laravel/go-framework (commit 30fc230), https://github.com/laravel/go

**Sekunder:**
- Flavio Copes, The complete guide to Laravel Go: https://flaviocopes.com/laravel-go/

---

## Lampiran — `internal/embedvite/embedvite.go` (untuk Opsi B; sudah diuji)

```go
// Package embedvite membuat tag <script>/<link> dari manifest Vite yang di-embed,
// meniru logika go.laravel.com/vite (Tags + collect) tanpa membaca disk.
package embedvite

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"html"
	"html/template"
	"io/fs"
	"slices"
	"strings"
)

type chunk struct {
	File    string   `json:"file"`
	CSS     []string `json:"css"`
	Imports []string `json:"imports"`
}

// Manifest adalah manifest Vite yang sudah di-parse dari embed.
type Manifest struct {
	chunks map[string]chunk
	Hash   string // dipakai sebagai versi aset Inertia
}

// Load membaca build/.vite/manifest.json atau build/manifest.json dari fsys
// (fsys berakar di public/, jadi path-nya "build/...").
func Load(fsys fs.FS) (*Manifest, error) {
	raw, err := fs.ReadFile(fsys, "build/.vite/manifest.json")
	if err != nil {
		if raw, err = fs.ReadFile(fsys, "build/manifest.json"); err != nil {
			return nil, fmt.Errorf("embedvite: manifest tidak ada di embed: jalankan npm run build sebelum go build: %w", err)
		}
	}
	m := &Manifest{}
	if err := json.Unmarshal(raw, &m.chunks); err != nil {
		return nil, err
	}
	h := fnv.New64a()
	h.Write(raw)
	m.Hash = fmt.Sprintf("%016x", h.Sum64())
	return m, nil
}

// Tags meniru Vite.Tags versi produksi: CSS dulu, lalu modulepreload, lalu script.
func (m *Manifest) Tags(nonce string, entries ...string) (template.HTML, error) {
	var css, preloads, scripts []string
	for _, entry := range entries {
		c, ok := m.chunks[entry]
		if !ok {
			return "", fmt.Errorf("embedvite: %s tidak ada di manifest", entry)
		}
		collect(m.chunks, entry, map[string]bool{}, &css, &preloads)
		if isCSS(c.File) {
			css = appendUnique(css, c.File)
		} else {
			scripts = appendUnique(scripts, c.File)
		}
	}
	var tags []string
	for _, f := range css {
		tags = append(tags, `<link rel="stylesheet" href="`+html.EscapeString("/build/"+f)+`"`+attr(nonce)+`>`)
	}
	for _, f := range preloads {
		if !slices.Contains(scripts, f) {
			tags = append(tags, `<link rel="modulepreload" href="`+html.EscapeString("/build/"+f)+`"`+attr(nonce)+`>`)
		}
	}
	for _, f := range scripts {
		tags = append(tags, `<script type="module" src="`+html.EscapeString("/build/"+f)+`"`+attr(nonce)+`></script>`)
	}
	return template.HTML(strings.Join(tags, "\n")), nil
}

func collect(chunks map[string]chunk, key string, seen map[string]bool, css, preloads *[]string) {
	if seen[key] {
		return
	}
	seen[key] = true
	c, ok := chunks[key]
	if !ok {
		return
	}
	for _, imp := range c.Imports {
		if dep, ok := chunks[imp]; ok {
			*preloads = appendUnique(*preloads, dep.File)
		}
		collect(chunks, imp, seen, css, preloads)
	}
	for _, f := range c.CSS {
		*css = appendUnique(*css, f)
	}
}

func attr(nonce string) string {
	if nonce == "" {
		return ""
	}
	return ` nonce="` + html.EscapeString(nonce) + `"`
}

func isCSS(p string) bool { return strings.HasSuffix(p, ".css") }

func appendUnique(xs []string, x string) []string {
	if slices.Contains(xs, x) {
		return xs
	}
	return append(xs, x)
}
```
