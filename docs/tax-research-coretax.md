# Riset Perpajakan PPh Orang Pribadi Pekerja Lepas/Serabutan & Alur SPT Tahunan di Coretax DJP

**Tanggal riset:** 6 Desember 2026 (Asia/Jakarta)
**Rujukan produk:** [PRD](./prd.md) (docs/prd.md) — "Asisten Pajak Pribadi Lokal WNI (Fokus Pekerja Serabutan & Upah Non-Resmi)"

> Tanda `[n]` di dokumen ini merujuk ke **Lampiran — Daftar Sumber Bernomor** di bagian paling akhir.

---

## Ringkasan Eksekutif

Bagi WNI pekerja lepas/serabutan tanpa bukti potong, keputusan terpenting setiap tahun pajak sudah terjadi **sebelum 31 Maret tahun berjalan**, yaitu apakah ia menyampaikan **Pemberitahuan Penggunaan NPPN** di Coretax (layanan AS.04-01). Jika pemberitahuan tidak disampaikan, ia dianggap memilih pembukuan (Pasal 450 PMK 81/2024).[1] Penentu kedua adalah apakah penghasilannya berasal dari **pekerjaan bebas** atau dari **kegiatan usaha**. Sejak **PP 20/2026** (22 April 2026), penghasilan pekerjaan bebas, termasuk kreator konten/influencer, secara tegas **tidak boleh** memakai PPh Final 0,5%.[2][3][4] Sebaliknya, usaha non-pekerjaan-bebas milik orang pribadi kini boleh memakai tarif 0,5% **tanpa batas waktu**, dengan omzet Rp500 juta pertama tetap tidak dikenai pajak.[5][6][7]

- **Hitungan inti (NPPN):** Penghasilan neto = peredaran bruto × persentase norma (menurut KLU dan wilayah, PER-17/PJ/2015).[8][9] PKP = neto − PTKP (mulai Rp54 juta). PPh dihitung dengan tarif progresif Pasal 17 UU HPP (5%–35%), lalu dikurangi kredit pajak yang **didukung bukti potong**.[10]
- **Implikasi produk:** dengan NPPN, biaya riil **tidak** dikurangkan terpisah karena norma sudah "mewakili" biaya. Fitur pencatatan biaya (PRD fitur B) hanya berdampak pada angka pajak jika pengguna menyelenggarakan **pembukuan**. Untuk mayoritas pengguna sasaran, nilai fitur ini terletak pada bukti dan perbandingan skema, bukan pada pengurangan pajak.
- **Risiko kelebihan bayar paling nyata:** PPh 21 bukan pegawai dipotong sebesar tarif Pasal 17 × 50% bruto per transaksi (PMK 168/2023).[11] Untuk pengguna NPPN dengan norma rendah (misalnya 32%) atau penghasilan di sekitar PTKP, potongan itu bisa melebihi pajak terutang setahun sehingga SPT menjadi **lebih bayar**. Aplikasi harus mendeteksi kondisi ini dan menjelaskan opsi pengembalian pendahuluan (OP lebih bayar ≤ Rp100 juta).[12]
- **Coretax:** SPT Tahunan OP sejak Tahun Pajak 2025 hanya satu format (induk + Lampiran 1–5, PER-11/PJ/2025). Formulir 1770/1770S/1770SS tidak dipakai lagi.[13] Musim lapor 2026 adalah tahun pertama lewat Coretax dan DJP memberi penghapusan sanksi sampai 30 April 2026 (KEP-55/PJ/2026).[14][15][16][17] Mulai 1 Oktober 2026, pembetulan SPT memakai skema **"replace"** (PER-12/PJ/2026).[18][19][20]

---

## 1. Dasar Hukum

| No. | Aturan | Judul/isi relevan | Status (per 6 Des 2026) | Tautan resmi/rujukan |
|---|---|---|---|---|
| 1 | UU 7/1983 tentang PPh s.t.d.t.d. UU 7/2021 (HPP) dan UU 6/2023 | Pasal 4 (objek), 6 (biaya boleh dikurangkan), 7 (PTKP), 9 (biaya tidak boleh dikurangkan), 14 (NPPN), 17 (tarif), 21 (pemotongan), 25 (angsuran) | Berlaku | peraturan.bpk.go.id (teks konsolidasi: perlu diunduh terpisah) |
| 2 | UU 6/1983 tentang KUP s.t.d.t.d. UU HPP | Batas waktu SPT (Pasal 3), denda telat lapor (Pasal 7), pembetulan (Pasal 8), bunga (Pasal 9), restitusi (Pasal 17B–17D), pembukuan/pencatatan (Pasal 28) | Berlaku | peraturan.bpk.go.id |
| 3 | PP 55/2022 tentang Penyesuaian Pengaturan di Bidang PPh | Bab X PPh Final 0,5% WP peredaran bruto tertentu (Pasal 56–60) | Berlaku, **diubah PP 20/2026** | https://peraturan.bpk.go.id/Details/233488/pp-no-55-tahun-2022 |
| 4 | **PP 20/2026** (perubahan PP 55/2022), LN 2026 No. 43 | Pasal 20A (suap bukan biaya), Pasal 56 ayat (4) (daftar pekerjaan bebas diperluas), Pasal 57 (subjek: OP, PT perorangan, koperasi), Pasal 58 (omzet digabung termasuk pekerjaan bebas & luar negeri), **Pasal 59 dihapus**, ketentuan peralihan Pasal II[4] | Ditetapkan & berlaku 22 April 2026[21] | Materi resmi DJP: https://www.pajak.go.id/sites/default/files/2026-06/Peraturan%20Pemerintah%20nomor%2020%20Tahun%202026.pdf[22] |
| 5 | PMK 81/2024 tentang Ketentuan Perpajakan dalam rangka Pelaksanaan Sistem Inti Administrasi Perpajakan | Pasal 450 (NPPN: syarat, batas pemberitahuan, akibat tidak memberitahu), Pasal 122–137 (PPYSTT), Pasal 157–159 (pengembalian)[23] | Berlaku sejak 1 Jan 2025; diubah terakhir **PMK 1/2026** (perubahan keempat, berlaku 22 Jan 2026; sebelumnya PMK 54/2025)[24][25] | https://jdih.kemenkeu.go.id/dok/pmk-81-tahun-2024 ; https://jdih.kemenkeu.go.id/dok/pmk-1-tahun-2026/summary |
| 6 | PER-17/PJ/2015 tentang Norma Penghitungan Penghasilan Neto | Pasal 4 (3 kelompok wilayah), Pasal 5 (neto = norma × bruto, per jenis usaha & wilayah), Lampiran I (persentase NPPN WP OP)[8][26][27] | Masih berlaku dan dirujuk DJP; belum ditemukan pengganti[28] | https://www.pajak.go.id/index.php/en/node/114299 (artikel DJP yang merujuk)[8][29] |
| 7 | **PER-11/PJ/2025** tentang Ketentuan Pelaporan PPh, PPN, PPnBM, dan Bea Meterai dalam rangka Coretax | Bentuk & petunjuk SPT Tahunan PPh OP (satu format: induk + Lampiran 1–5) | Berlaku sejak 22 Mei 2025; **diubah PER-12/PJ/2026** | Formulir resmi: https://pajak.go.id/sites/default/files/2025-12/SPT%20Tahunan%20PPh%20OP_Kertas%202025.pdf[30] |
| 8 | **PER-12/PJ/2026** (perubahan PER-11/PJ/2025) | Pembetulan SPT skema "replace" menggantikan "delta" | Ditetapkan 28 Sep 2026; berlaku 1 Okt 2026 untuk pembetulan TP 2025 dst.[18][31][19] | Artikel DJP: https://pajak.go.id/en/node/120654 (hanya terbaca cuplikannya) |
| 9 | PMK 168/2023 (pelaksanaan PP 58/2023) | Pasal 12 ayat (3): DPP PPh 21 bukan pegawai = 50% bruto; Pasal 16 ayat (3): tarif Pasal 17 × DPP, tidak kumulatif[32] | Berlaku sejak 1 Jan 2024 | Rujukan sekunder: DDTCNews (lihat Daftar Rujukan) |
| 10 | KEP-55/PJ/2026 | Penghapusan sanksi telat lapor/bayar SPT Tahunan OP TP 2025 hingga 1 bulan setelah jatuh tempo (s.d. 30 April 2026) | Ditetapkan 27 Mar 2026; khusus TP 2025, sudah berakhir[16] | https://pajak.go.id/id/siaran-pers/pemerintah-berikan-relaksasi-pelaporan-spt-tahunan-orang-pribadi-sanksi-administratif[15] |
| 11 | KMK 57/MK/EF.2/2026 | Tarif bunga sanksi periode 1–31 Desember 2026[33] | Berlaku Des 2026 (berganti tiap bulan) | https://fiskal.kemenkeu.go.id/informasi-publik/kmk-tarif-bunga |
| 12 | PMK 39/2018 s.t.d.d. PMK 119/2024 | Pengembalian pendahuluan; OP lebih bayar ≤ Rp100 juta[34][35] | Berlaku | Rujukan: jawaban resmi @kring_pajak & Ortax (sekunder) |
| 13 | PER-2/PJ/2024 (bukti potong PPh 21/26) | Bentuk bukti potong termasuk BP21 bukan pegawai | **Perlu verifikasi** status pasca-Coretax (PER-11/PJ/2025 & PER-12/PJ/2026 juga mengatur bupot) | belum terverifikasi |

---

## 2. Penentuan Penghasilan Neto & Pengurang

### 2.1 Tiga jalur penghitungan bagi OP usaha/pekerjaan bebas

| Jalur | Siapa | Dasar | Biaya riil dikurangkan? | Kewajiban administrasi |
|---|---|---|---|---|
| **Pembukuan** | Wajib bagi OP usaha/pekerjaan bebas; *default* bila tidak memberitahukan NPPN[36] | Pasal 28 UU KUP; Pasal 6 & 9 UU PPh | **Ya**, sepanjang memenuhi Pasal 6 dan tidak dilarang Pasal 9 (plus Pasal 20A PP 20/2026: suap/gratifikasi bukan biaya)[4] | Laporan keuangan; SPT memakai Lampiran 3A-1/3A-2/3A-3 (dagang/jasa/industri) |
| **NPPN + pencatatan** | OP usaha/pekerjaan bebas dengan peredaran bruto **< Rp4,8 miliar** setahun **dan** memberitahukan DJP dalam 3 bulan pertama tahun pajak[37][36][38][39] | Pasal 14 UU PPh; Pasal 450 PMK 81/2024; PER-17/PJ/2015 | **Tidak.** Neto = bruto × norma[40] | Pencatatan peredaran bruto; SPT memakai Lampiran 3B Bagian C dan Lampiran 3A-4 Bagian A[41] |
| **PPh Final 0,5% (PP 55/2022 jo. PP 20/2026)** | OP dengan omzet usaha ≤ Rp4,8 miliar, **khusus untuk penghasilan usaha selain pekerjaan bebas**[4] | Pasal 56–60 PP 55/2022 jo. PP 20/2026 | Tidak relevan (pajak = 0,5% × omzet di atas Rp500 juta kumulatif)[42] | Setor bulanan; SPT memakai Lampiran 3B Bagian A dan Lampiran 2 Bagian A |

Catatan penting: penghasilan yang dikenai PPh final **tidak** dihitung dengan norma (Pasal 3 ayat (2) PER-17/PJ/2015).[43][44][26] Jadi satu orang bisa memakai PP 55 untuk dagangan dan NPPN untuk jasa pekerjaan bebasnya. Namun **batas Rp4,8 miliar** untuk kriteria subjek PP 55 kini dihitung dari **seluruh** peredaran bruto usaha dan pekerjaan bebas, final maupun non-final, termasuk dari luar negeri (Pasal 58 PP 20/2026).[6][4]

### 2.2 Syarat & batas waktu pemberitahuan NPPN (terverifikasi)

- **Syarat:** WP orang pribadi (bukan badan) yang melakukan kegiatan usaha dan/atau pekerjaan bebas dengan peredaran bruto **kurang dari Rp4,8 miliar** dalam satu tahun pajak.[45][46][47] Peredaran bruto suami/istri yang digabung juga dihitung (Panduan Coretax DJP).[48]
- **Batas waktu:** dalam **3 bulan pertama** tahun pajak bersangkutan, yaitu paling lambat **31 Maret** (Pasal 450 ayat (2) PMK 81/2024).[26][49] WP baru: paling lambat 3 bulan sejak terdaftar atau akhir tahun pajak, mana yang lebih dulu (Pasal 450 ayat (3)).[50][51] Contoh resmi Kring Pajak: terdaftar 28 Januari 2026, batasnya 27 Maret 2026.[1][50]
- **Akibat terlambat:** WP **dianggap memilih menyelenggarakan pembukuan**.[1][52] DJP menyatakan layanan pemberitahuan di Coretax **ditutup** setelah 31 Maret, dan sistem menampilkan notifikasi penolakan.[36][51]
- **Berlaku per tahun pajak:** pemberitahuan dipilih untuk satu tahun pajak tertentu, sehingga harus diulang **setiap tahun**.[52]
- **Suami-istri NPWP gabung:** bila istri punya penghasilan usaha/pekerjaan bebas dan kewajibannya digabung dengan suami, pemberitahuan NPPN **disampaikan lewat akun Coretax suami** dalam jangka waktu yang sama.[53][48]
- **Pemberitahuan tepat waktu dianggap disetujui**, kecuali pemeriksaan membuktikan syarat tidak terpenuhi (Pasal 2 ayat (2) PER-17/PJ/2015).[54][8][9]

**Cara di Coretax (terverifikasi dari panduan pajak.go.id dan DDTCNews):**
1. Login ke Portal Wajib Pajak Coretax (coretaxdjp.pajak.go.id) dengan NIK/NPWP 16 digit.[55]
2. Pastikan **KLU** di profil sudah benar (DJP menganjurkan pemutakhiran KLU lebih dulu).[56][13]
3. Menu **Layanan Wajib Pajak → Layanan Administrasi → Buat Permohonan Layanan Administrasi → AS.04 Pemberitahuan Penggunaan NPPN dan Pembukuan Stelsel Kas → AS.04-01 Pemberitahuan Penggunaan NPPN**.[45][50][51]
4. Klik "Alur Kasus", isi data (tahun pajak, peredaran bruto), klik **Simpan**, lalu **Create PDF**.[55][48]
5. Tandatangani dengan **Kode Otorisasi DJP/Sertifikat Elektronik**, lalu klik **Submit**.[55][48]
6. Proses selesai bila status kasus "ditutup" dan sudah terbit **Bukti Penerimaan Elektronik (BPE)** serta **Surat Pemberitahuan Penggunaan NPPN** di dokumen kasus.[56][50]

Saluran lain menurut DJP: KPP (*borderless*), pos, atau Kring Pajak 1500200.[13]

**Pengecualian TP 2025 (perlu verifikasi detail):** karena transisi ke Coretax, DJP mengizinkan pemberitahuan NPPN TP 2025 disampaikan terlambat. Artikel KPP Pulogadung di opini.kemenkeu.go.id (artikel opini, bukan peraturan) menyatakan "Pemberitahuan NPPN dapat disampaikan hingga 31 Desember 2025 melalui aplikasi Coretax", sementara sumber sekunder lain menyebut "sebelum melaporkan SPT TP 2025". Relaksasi ini **tidak** berlaku untuk TP 2026. Untuk TP 2026 batasnya 31 Maret 2026 dan sudah lewat.[51] Pengguna yang belum memberitahu untuk TP 2026 **secara hukum termasuk WP pembukuan** untuk TP 2026.

### 2.3 Tabel NPPN relevan (PER-17/PJ/2015 Lampiran I)

Wilayah (Pasal 4 ayat (1) PER-17/PJ/2015, **terverifikasi**):
- (a) **10 ibu kota provinsi:** Medan, Palembang, Jakarta, Bandung, Semarang, Surabaya, Denpasar, Manado, Makassar, Pontianak;[37][26]
- (b) **ibu kota provinsi lainnya**;
- (c) **daerah lainnya**.[37][8][57]

| KLU | Uraian | 10 Ibu Kota | Ibu Kota Lain | Daerah Lain | Status sumber |
|---|---|---|---|---|---|
| 69100 | Jasa hukum (pengacara/notaris) | 51% | 50% | 50% | Sekunder (Hukumonline, alatpajak)[40][8] |
| 69200 | Jasa akuntansi, pembukuan, konsultasi pajak | 50% | 50% | 50% | Sekunder; contoh dokumen pelatihan[8][57] |
| 86xxx | Praktik dokter | 50% | 50% | 50% | **Resmi** (artikel DJP: dokter 50% di semua wilayah)[58][59] |
| 62010 | Pemrograman komputer | 50% | 50% | 50% | Sekunder (salinan Lampiran I)[60][61][62] |
| 62020 | Konsultasi komputer & manajemen fasilitas komputer | 50% | 50% | 50% | Sekunder |
| 74100 | Jasa perancangan khusus (desain grafis, interior, mode) | 32% | 31% | 29% | Sekunder (dua salinan cocok)[63][60][38] |
| 74201 | Jasa fotografi | 50% | belum terverifikasi | belum terverifikasi | Sekunder (Ortax), sumber lain bertentangan[46] |
| 74902 | Jasa konsultasi bisnis & broker bisnis | 50% | 50% | 50% | Sekunder (salinan Lampiran I)[64] |
| 85499 | Jasa pendidikan lainnya swasta (kandidat guru les privat) | 30% | 27,5% | 25% | Sekunder[64] |
| 90002 | Kegiatan pekerja seni (penulis, pengarang, aktor, penyanyi, pemain musik) | 50% | 50% | 50% | Sekunder[57][65][64] |
| 96999 | Jasa perorangan lainnya YTDL | 50% (Jakarta) | belum terverifikasi | belum terverifikasi | Sekunder (DDTCNews)[66] |
| 49421/49422/49424 (angkutan taksi/sewa/ojek), 95xxx (reparasi), 43xxx (konstruksi khusus), 47xxx (eceran) | — | belum terverifikasi | belum terverifikasi | belum terverifikasi | Lampiran I resmi gagal diakses |

**Aturan desain:** persentase norma di paket aturan aplikasi harus diisi dari **PDF resmi Lampiran I PER-17/PJ/2015** (pajak.go.id). Angka sekunder di atas hanya boleh dipakai sebagai nilai sementara yang ditandai "belum terverifikasi". Kode KLU di lampiran memakai basis KBLI 2009, jadi pemetaan ke KLU di profil Coretax harus diverifikasi.

### 2.4 Rumus langkah demi langkah (jalur NPPN)

1. **Kelompokkan bruto** per jenis usaha/pekerjaan bebas (KLU) **dan** per wilayah tempat kegiatan.[8][37] Kecualikan penghasilan yang sudah dikenai PPh final dan yang bukan objek pajak.
2. **Neto per kelompok** = bruto kelompok × persentase norma (Pasal 5 PER-17/PJ/2015).[8][9][27]
3. **Neto usaha/pekerjaan bebas** = Σ neto per kelompok, masuk ke Lampiran 3A-4 Bagian A, lalu ke Induk B.1.b.5).[67]
4. **Tambahkan neto lain:** penghasilan dari pekerjaan (Induk B.1.a / L1 Bagian D), penghasilan dalam negeri lainnya non-final (L3A-4 Bagian B), dan penghasilan luar negeri (L2 Bagian C).
5. **Kurangi pengurang penghasilan neto** bila ada, misalnya zakat/sumbangan keagamaan wajib melalui lembaga resmi atau kompensasi kerugian (Induk C.3, Lampiran 5). Kompensasi kerugian secara prinsip hanya relevan bagi WP pembukuan (perlu verifikasi untuk kasus NPPN).
6. **Kurangi PTKP** sesuai status pada awal tahun pajak, sehingga diperoleh **PKP**. PKP **dibulatkan ke bawah ke ribuan penuh**.[10] Aturan ini disebut sumber sekunder dan dikenal dari Pasal 17 UU PPh, tetapi nomor ayat setelah UU HPP **perlu verifikasi**.
7. **PPh terutang** = tarif Pasal 17 atas PKP (berlapis), lalu kurangi pengurang PPh terutang bila ada (Lampiran 5 Bagian C).[68]
8. **Kredit pajak** = PPh yang dipotong pihak lain **dengan bukti potong** (L1 Bagian E) + angsuran PPh 25 yang dibayar + STP PPh 25 (pokok).
9. **PPh kurang/lebih bayar** = PPh terutang − kredit (Induk E.11a).

### 2.5 Biaya yang boleh/tidak boleh dikurangkan (hanya untuk jalur pembukuan)

- **Boleh (Pasal 6 UU PPh, garis besar):** biaya untuk mendapatkan, menagih, dan memelihara penghasilan, seperti bahan, sewa, transportasi kerja, penyusutan alat kerja (misalnya laptop/kamera, lewat Lampiran 3C), bunga, dan biaya promosi. Biaya promosi/entertainment wajib didukung daftar nominatif (Induk I.14f, Lampiran 3D).
- **Tidak boleh (Pasal 9 UU PPh, garis besar):** biaya pribadi/konsumsi, PPh itu sendiri, sumbangan non-wajib, sanksi pajak, dan **suap/gratifikasi** (Pasal 20A PP 20/2026, baru).[4]
- **Pengurang khusus yang juga berlaku bagi pengguna NPPN:** zakat/sumbangan keagamaan wajib (dengan bukti, Induk J.b) dicatat sebagai **pengurang penghasilan neto**, bukan sebagai biaya.

> Daftar rinci Pasal 6 & 9 di atas adalah ringkasan. Teks pasal lengkap belum diambil dalam sesi riset ini, jadi verifikasi ke teks resmi UU PPh di peraturan.bpk.go.id sebelum dikodekan.

---

## 3. PTKP & Tarif Pasal 17

### 3.1 PTKP (Pasal 7 UU PPh; besaran terkini Rp54 juta, terverifikasi DJP)

| Status | PTKP/tahun |
|---|---|
| TK/0 | Rp54.000.000[69][47] |
| TK/1 · TK/2 · TK/3 | Rp58.500.000 · Rp63.000.000 · Rp67.500.000 |
| K/0 · K/1 · K/2 · K/3 | Rp58.500.000 · Rp63.000.000 · Rp67.500.000 · Rp72.000.000 |
| K/I/0 … K/I/3 (penghasilan istri digabung) | Rp112.500.000 … Rp126.000.000 (tambahan Rp54 juta untuk istri) |

Komponen: Rp54 juta untuk diri WP, +Rp4,5 juta bila kawin, +Rp4,5 juta per tanggungan sedarah/semenda lurus satu derajat dan anak angkat, **maksimal 3 orang**, +Rp54 juta bila penghasilan istri digabung.[10][68] Status PTKP ditentukan oleh **keadaan pada awal tahun pajak** (prinsip Pasal 7 ayat (2) UU PPh; perlu verifikasi kutipan pasal).[70]

**Suami-istri (terverifikasi dari formulir PER-11/PJ/2025 & Coretaxpedia):** status kewajiban dipilih antara gabung (istri tidak ber-NPWP sendiri atau NPWP-nya dinonaktifkan, lapor lewat akun suami), **PH** (pisah harta), atau **MT** (memilih terpisah).[71] PH/MT wajib mengisi Induk A.7–A.8 dan **Lampiran 4 Bagian B** (penghitungan PPh terutang bagi suami-istri yang terpisah), yaitu PPh dihitung atas penghasilan neto gabungan lalu dibagi proporsional.[72][73] Sejak pemadanan, **NIK berfungsi sebagai NPWP** bagi penduduk (login Coretax memakai NIK/NPWP 16 digit).[74][75]

### 3.2 Tarif progresif Pasal 17 ayat (1) huruf a UU PPh (UU HPP; terverifikasi DJP)

| Lapisan PKP setahun | Tarif | Pajak kumulatif di batas atas |
|---|---|---|
| s.d. Rp60.000.000 | 5% | Rp3.000.000 |
| >Rp60 juta s.d. Rp250 juta | 15% | Rp31.500.000 |
| >Rp250 juta s.d. Rp500 juta | 25% | Rp94.000.000 |
| >Rp500 juta s.d. Rp5 miliar | 30% | Rp1.444.000.000 |
| >Rp5 miliar | 35% | —[76][77][78] |

---

## 4. Skema: PP 55/2022 jo. PP 20/2026 vs NPPN vs Pembukuan

### 4.1 Status PP 55/2022 setelah PP 20/2026 (terverifikasi dari materi resmi DJP)

- **Tarif tetap 0,5%** dari peredaran bruto. Omzet **Rp500 juta pertama** setahun bagi OP tetap tidak dikenai PPh (Pasal 60 ayat (2) PP 55/2022, tidak diubah).[5][79][42]
- **Pasal 59 dihapus:** OP dan PT perorangan dapat memakai tarif final **sampai tidak lagi memenuhi kriteria atau memilih ketentuan umum**. Batas 7 tahun bagi OP sudah tidak berlaku.[80][81][4]
- **Peralihan (Pasal II):** OP yang jangka waktunya berakhir di TP 2024 tetap boleh memakai tarif final untuk **TP 2025 dan 2026**.[82] Yang berakhir di TP 2025 boleh untuk TP 2026. DJP menegaskan ini bukan pembatasan sampai 2026, karena sejak 2027 dasarnya adalah penghapusan Pasal 59. OP yang menjadi **tidak memenuhi kriteria** karena PP 20/2026 (misalnya pekerjaan bebas) boleh tetap memakai PPh final **sampai akhir 2026**.[83][4]
- **Pekerjaan bebas dikecualikan (Pasal 56 ayat (3) huruf a & ayat (4)):** tenaga ahli (pengacara, akuntan, arsitek, dokter, konsultan, notaris, PPAT, penilai, aktuaris, dan **tenaga ahli sejenis lainnya**); pemain musik, pembawa acara, penyanyi, pelawak, bintang film/sinetron/iklan, sutradara, kru film, foto model, peragawan/wati, pemain drama, penari, **pemahat, pelukis, pembuat/pencipta konten daring (influencer, selebgram, bloger, vloger, dan sejenisnya), dan seniman lainnya**; olahragawan; penasihat, pengajar, pelatih, penceramah, penyuluh, moderator, dan profesi sejenis; pengarang, peneliti, penerjemah, dan sejenisnya; agen iklan; pengawas/pengelola proyek; **perantara atau orang yang menemukan pelanggan**; petugas penjaja barang dagangan; agen asuransi; distributor MLM/penjualan langsung.[3][22][84][4]
- **Kriteria omzet (Pasal 58 baru):** jumlah seluruh peredaran bruto usaha **dan** pekerjaan bebas, final maupun non-final, termasuk luar negeri.[6][22] Contoh resmi DJP: dagang Rp2 M + penceramah Rp1,5 M + jasa konstruksi final Rp2,5 M = Rp6 M (> Rp4,8 M), sehingga dagangannya **tidak** lagi boleh memakai tarif 0,5%.[4]

### 4.2 Pohon keputusan (untuk dikodekan, per tahun pajak)

```
MULAI (tahun pajak T)
│
├─ Q1. Apakah ada penghasilan dari usaha/pekerjaan bebas (bukan gaji dari pemberi kerja)?
│     ├─ Tidak → jalur penghasilan dari pekerjaan/lainnya (di luar cakupan MVP)
│     └─ Ya ↓
│
├─ Q2. Total peredaran bruto usaha + pekerjaan bebas (final + non-final + luar negeri, gabung suami-istri bila NPWP gabung) > Rp4,8 M?
│     ├─ Ya → WAJIB PEMBUKUAN; PP 55 tidak boleh; NPPN tidak boleh
│     └─ Tidak ↓
│
├─ Q3. Pisahkan tiap sumber penghasilan:
│     ├─ (a) Termasuk daftar PEKERJAAN BEBAS Pasal 56(4) PP 20/2026?
│     │       ├─ Ya → TIDAK boleh PP 55 (kecuali peralihan s.d. akhir TP 2026 bagi yang sudah memakai PP 55)
│     │       │        → ke Q4
│     │       └─ Tidak (usaha dagang/jasa biasa, mis. warung, reparasi, jasa angkut — klasifikasi perlu dicek)
│     │                → boleh PP 55 Final 0,5% (omzet ≤ Rp500 jt kumulatif: Rp0)
│     │                → atau memilih ketentuan umum (lalu ke Q4)
│
├─ Q4. Untuk penghasilan NON-FINAL: apakah Pemberitahuan NPPN tahun T sudah disampaikan ≤ 31 Maret T
│       (atau ≤ 3 bulan sejak terdaftar bagi WP baru) dan ada BPE-nya?
│     ├─ Ya → NPPN: neto = bruto × norma(KLU, wilayah); cukup pencatatan
│     └─ Tidak → PEMBUKUAN: neto = bruto − biaya sah (Pasal 6/9) — wajib laporan keuangan
│
└─ Q5. Untuk tahun T+1: ingatkan pengguna memberi tahu NPPN sebelum 31 Maret T+1
        dan bandingkan proyeksi NPPN vs pembukuan berdasarkan catatan biaya tahun T
```

### 4.3 Perbandingan ringkas

| Aspek | PP 55 Final 0,5% | NPPN | Pembukuan |
|---|---|---|---|
| Cocok untuk | Usaha non-pekerjaan-bebas, margin tinggi | Jasa/pekerjaan bebas dengan biaya riil < (1 − norma) | Biaya riil besar dan terdokumentasi |
| PTKP berlaku? | Tidak atas penghasilan final (yang berlaku pembebasan Rp500 juta omzet) | Ya | Ya |
| Bisa rugi/kompensasi? | Tidak | Tidak (neto selalu positif) | Ya |
| Beban administrasi | Setor bulanan + pencatatan | Pencatatan + pemberitahuan tahunan | Laporan keuangan lengkap |
| Lampiran SPT | L3B Bag. A, L2 Bag. A | L3B Bag. C, L3A-4 Bag. A | L3A-1/2/3 (+L3C/L3D) |

---

## 5. PPh 21 Bukan Pegawai, Angsuran PPh 25, Penghasilan Luar Negeri/Platform

- **PPh 21 bukan pegawai (PMK 168/2023):** dipotong sebesar **tarif Pasal 17 × 50% × penghasilan bruto** per pembayaran, **tanpa akumulasi** dan tanpa PTKP. Contoh DJP: honor Rp3.000.000, dipotong 5% × 50% × Rp3.000.000 = Rp75.000.[85][86][87] Jadi tarif efektifnya minimal **2,5% dari bruto**. Potongan ini adalah **kredit pajak** di SPT (L1 Bagian E) **jika ada bukti potong**. Di Coretax, bukti potong yang diterbitkan pemotong lewat e-Bupot tampil otomatis (*prepopulated*) setelah tombol **Posting**.[75][88]
- **Tanpa bukti potong = tanpa kredit:** pengguna sasaran yang dibayar tunai oleh individu (bukan pemotong) tidak punya kredit pajak, sehingga seluruh PPh terutang menjadi kurang bayar yang disetor sendiri.
- **Angsuran PPh 25:** formulir SPT memuat Bagian H, yaitu (13a) angsuran = 1/12 × (PPh terutang − kredit PPh dipotong) bagi yang hanya menerima penghasilan teratur, (13b) penghitungan tersendiri (Lampiran 4 Bagian A), dan (13c) **OPPT 0,75% dari bruto per bulan per tempat usaha**. Definisi OPPT dalam PMK 1/2026 **mengecualikan jasa sehubungan dengan pekerjaan bebas**.[89] KAP-KJS setoran masa: **411125-100** (PPh 25 OP) dan **411125-101** (PPh 25 OP pengusaha tertentu).[90][91] Rumus angsuran PPh 25 rinci bagi WP NPPN non-OPPT mengikuti Pasal 25 UU PPh dan **perlu verifikasi** terhadap petunjuk pengisian PER-11/PJ/2025.
- **Penghasilan luar negeri/platform asing:** dilaporkan di **Lampiran 2 Bagian C** (penghasilan neto luar negeri, kredit pajak luar negeri) dan Induk B.1.d. Untuk kriteria PP 55, omzet luar negeri **ikut dihitung** (Pasal 58 PP 20/2026).[4] Perlakuan kurs, pemotongan oleh platform dalam negeri, dan kredit Pasal 24 rinci **perlu verifikasi**.

---

## 6. Alur Coretax Langkah demi Langkah (SPT Tahunan PPh OP)

### 6.1 Fakta kunci

- **Dasar:** PMK 81/2024 (s.t.d.t.d. PMK 1/2026) dan PER-11/PJ/2025 (s.t.d.d. PER-12/PJ/2026).
- **Bentuk:** satu SPT Tahunan PPh OP berisi **Induk + Lampiran 1–5**. Formulir 1770, 1770S, dan 1770SS **tidak dipakai lagi** mulai TP 2025.[13] Lampiran yang muncul tergantung jawaban pertanyaan di Induk.[92][93]
- **Lampiran wajib bagi semua OP:** **Lampiran 1 Bagian A (Harta pada Akhir Tahun Pajak)** dan **Lampiran 1 Bagian C (Daftar Anggota Keluarga yang Menjadi Tanggungan)**, diisi "-" bila tidak ada tanggungan.[73]
- **Batas lapor:** 3 bulan setelah akhir tahun pajak, yaitu **31 Maret**.[73][94] Untuk TP 2026, batasnya **31 Maret 2027**.[95]
- **TP 2025 (dilapor 2026) adalah tahun pertama SPT OP lewat Coretax.** Rakhmat Hidayat, Kepala Seksi Pelayanan KPP Madya Surabaya (pajak.go.id, Februari 2026), menyatakan: "Sistem Coretax DJP ini sudah berlaku sejak 1 Januari 2025, dan tahun 2026 ini menjadi tahun pertama pelaksanaan pelaporan SPT Tahunan menggunakan sistem tersebut."
- **SPT kertas** masih dimungkinkan bagi OP yang memenuhi 8 kriteria, antara lain SPT nihil/kurang bayar, belum pernah lapor elektronik, dan tanpa konsultan.[73] Kanal tambahan: **Coretax Form** (unduh PDF, isi offline, unggah; tersedia sejak 25 Februari 2026). Menurut siaran pers DJP SP-7/2026, Coretax Form khusus untuk OP yang "menyampaikan SPT Tahunan dengan status Nihil, serta tidak menggunakan Norma Penghitungan Penghasilan Neto", sehingga **pengguna NPPN tidak dapat memakai Coretax Form**. Kanal lain adalah aplikasi seluler.

### 6.2 Persiapan akun

1. **Aktivasi akun Coretax:** pengguna lama DJP Online cukup memakai "lupa kata sandi" pada login pertama. EFIN tidak lagi menjadi syarat utama.[71][96]
2. **Kode Otorisasi DJP:** menu **Portal Saya → Permintaan Kode Otorisasi/Sertifikat Elektronik**, pilih jenis "**Kode Otorisasi DJP**", buat *passphrase*, centang pernyataan, lalu **Simpan**.[97][98] Passphrase inilah "tanda tangan elektronik" untuk SPT dan layanan seperti pemberitahuan NPPN.[99][48]
3. Periksa **profil**: KLU, data unit keluarga/tanggungan, dan status PH/MT.

### 6.3 Membuat dan mengisi SPT (istilah menu terverifikasi dari pajak.go.id/Coretaxpedia)

1. Menu **Surat Pemberitahuan (SPT) → Surat Pemberitahuan (SPT) → Buat Konsep SPT**.[93][100]
2. Pilih **PPh Orang Pribadi**, lalu **Lanjut**.[100]
3. Jenis periode **SPT Tahunan**, periode **Januari–Desember [tahun]**, lalu **Lanjut**.[97]
4. **Model SPT: Normal** (atau Pembetulan), lalu **Buat Konsep SPT**. Konsep muncul di daftar Konsep SPT.[97]
5. Buka konsep, lalu klik **Posting** agar data *prepopulated* terisi: bukti potong, angsuran PPh 25 (Induk D.10b terisi otomatis dari pembayaran), harta tahun lalu, dan anggota keluarga. Data hasil *prefill* **tetap harus dicek**.[75][88]
6. **Isi Induk** sesuai pertanyaan:
   - A. Identitas & status suami-istri (PH/MT);
   - B.1.a penghasilan dari pekerjaan, lalu L1 Bagian D;
   - B.1.b "Apakah Anda menerima penghasilan dalam negeri dari usaha dan/atau pekerjaan bebas?"
     - 2) PBT final → **L3B Bagian A**; OPPT → **L3B Bagian B**;
     - 3) "Apakah Anda menggunakan norma…?" → "Ya, saya berhak menggunakan Norma Penghitungan Penghasilan Neto" → isi **L3B Bagian C** dan **L3A-4 Bagian A**;[73]
     - 4) bila pembukuan → **L3A-1/3A-2/3A-3**;
   - B.1.c penghasilan dalam negeri lainnya → **L3A-4 Bagian B**;
   - B.1.d penghasilan luar negeri → **L2 Bagian C**;
   - C. Penghitungan PPh terutang (C.3 pengurang penghasilan neto → **Lampiran 5 Bagian A/B**; C.5 PTKP; C.6 PKP; C.7 PPh terutang; C.8 → L5 Bagian C);
   - D. Kredit pajak (D.10a → **L1 Bagian E**; D.10b angsuran PPh 25; D.10c STP PPh 25);
   - E. Kurang/lebih bayar;
   - F. Pembetulan;
   - G. Permohonan pengembalian (bila lebih bayar);
   - H. Angsuran PPh 25 tahun berikutnya;
   - I. Pernyataan transaksi lainnya: I.14a harta (L1 Bagian A), I.14b utang (L1 Bagian B), I.14c penghasilan final (**L2 Bagian A**), I.14d bukan objek pajak (**L2 Bagian B**), I.14e penyusutan (L3C), I.14f entertainment/promosi (L3D);
   - J. Lampiran tambahan (bukti zakat, dan lain-lain);
   - K. Pernyataan/penanda tangan.
7. Klik **Simpan Konsep**.

### 6.4 Membayar kurang bayar

- Formulir resmi: kekurangan bayar **dilunasi sebelum SPT disampaikan**, melalui deposit pajak, SSP/kode billing, pemindahbukuan, atau pengembalian ke deposit. Bukti bayar menjadi lampiran tambahan.[73]
- Di Coretax, klik **Bayar dan Lapor**, lalu pilih **Deposit Pajak** (bila saldo cukup) atau **Buat Kode Billing**. Kode billing dari SPT memakai **KAP-KJS 411125-200** (Tahunan PPh OP), terisi otomatis. Sumber sekunder (Pajakku) menyebut menu **Layanan Mandiri Kode Billing** tidak menyediakan 411125-200, sehingga jangan membuat billing manual untuk PPh 29. Isi deposit memakai KAP-KJS **411618-100** (sekunder).
- Menurut sumber sekunder, masa aktif kode billing mandiri **7 hari**. Setelah pembayaran tercatat, SPT diproses dan BPE terbit.[99]

### 6.5 Tanda tangan, kirim, BPE

- Pada **Bayar dan Lapor**, pilih penyedia penandatangan **Kode Otorisasi DJP**, masukkan passphrase, lalu **Simpan → Konfirmasi Tanda Tangan**.[97]
- SPT berpindah ke menu **SPT Dilaporkan**. Unduh **Bukti Penerimaan Elektronik (BPE)** di sana.[99]
- Error yang tercatat di Coretaxpedia antara lain "Incorrect signer passphrase", "Deposit berkurang, SPT tetap di konsep", "Gagal simpan permohonan NPPN", dan "Kendala penambahan data anak".[100]

### 6.6 Lebih bayar (Induk G)

Pilihan di formulir resmi: **"Dikembalikan melalui pemeriksaan"** (Pasal 17B UU KUP) atau **"Dikembalikan melalui permohonan pengembalian pendahuluan"**, disertai nomor rekening.[73][35] OP dengan lebih bayar **≤ Rp100 juta** dapat memakai pengembalian pendahuluan. SKPPKP terbit paling lama **15 hari kerja** (PMK 39/2018 s.t.d.d. PMK 119/2024, dikutip Kring Pajak).[34][12] Menurut sumber sekunder, pilihan ini tetap memicu penelitian dan pengawasan berbasis risiko.[12] Bagi OP UMKM dengan omzet ≤ Rp500 juta yang kelebihan dipotong PPh final, tersedia **PPYSTT** lewat menu **Pembayaran → Formulir Restitusi Pajak** (Pasal 122 PMK 81/2024; Induk I.14h).

### 6.7 Pengalaman musim lapor 2026 & perubahan untuk TP 2026 (dilapor 2027)

- **KEP-55/PJ/2026 (27 Mar 2026):** sanksi telat lapor SPT OP TP 2025 dan telat bayar PPh 29 dihapus bila dilakukan s.d. **30 April 2026**.[16][17] STP yang sudah terbit dihapus secara jabatan. Alasan DJP: adaptasi Coretax dan banyaknya libur (Nyepi/Idulfitri). DJP menegaskan ini **bukan perpanjangan batas waktu**.[17] Penerimaan SPT: 11.226.740 per 14 April 2026[15], dan menurut data DJP yang dikutip IKPI (6 Juni 2026) mencapai 13.593.754 per akhir Mei 2026, "baru setara sekitar 89% dari target… sebanyak 15.273.761 SPT" (kurang sekitar 1,68 juta SPT).
- **Masalah tercatat:** banyak WP belum familier dengan Coretax; ada kendala aktivasi (validasi HP, foto), passphrase, dan data keluarga. Direktur P2Humas DJP Inge Diana Rismawanti (DDTCNews, 11 November 2026) menyatakan DJP "telah mengirimkan email imbauan resmi kepada 475.698 wajib pajak yang terindikasi melakukan penghapusan bukti potong PPh" di SPT TP 2025 dan meminta verifikasi serta pembetulan. Menurut Dirjen Pajak Bimo Wijayanto (detikFinance), sekitar 3.722.959 bupot terhapus dengan potensi PPh sekitar Rp2,01 triliun. Ini menunjukkan data bupot dicocokkan sistem.
- **Perubahan untuk TP 2026:**
  1. **PP 20/2026** mengubah perlakuan pekerjaan bebas dan omzet gabungan. Peralihan berakhir 31 Des 2026 bagi yang tidak lagi memenuhi kriteria.[4]
  2. **PER-12/PJ/2026**, berlaku 1 Okt 2026: pembetulan memakai skema **replace**. Coretax menghitung kurang/lebih bayar dari SPT pembetulan terakhir dibandingkan seluruh pembayaran dan restitusi yang sudah diterima.[18][31][20] Sumber sekunder menyebut Pasal 129A: permohonan restitusi atas SPT sebelumnya gugur saat pembetulan.[20] Lampiran PER-11/PJ/2025 huruf A, B, E, G, H diubah, tetapi apakah formulir SPT OP TP 2026 berbeda **belum terverifikasi**.
  3. Tidak ada relaksasi sanksi yang diumumkan untuk TP 2026 per tanggal riset. Dirjen Pajak Bimo Wijayanto, dikutip IKPI (6 Juni 2026), menyatakan: "Jadi ya tinggal bayar denda saja kalau wajib pajak telat (lapor SPT)… kalau orang pribadi Rp 100.000."

---

## 7. Daftar Gotchas

| # | Jebakan | Dampak | Cara mencegah (di aplikasi) | Rujukan |
|---|---|---|---|---|
| 1 | Lupa/terlambat pemberitahuan NPPN (batas 31 Maret, berlaku per tahun) | Dianggap WP pembukuan; tidak boleh pakai norma; risiko koreksi saat pemeriksaan[36][51] | Pengingat Januari–Maret; simpan nomor BPE NPPN sebagai prasyarat jalur NPPN | Pasal 450 PMK 81/2024 |
| 2 | Mengira relaksasi NPPN TP 2025 berlaku juga untuk TP 2026 | Salah jalur hitung | Paket aturan per tahun dengan flag `nppn_late_allowed` | Artikel DJP & sekunder |
| 3 | Salah KLU atau wilayah norma | Neto salah (contoh: 32% vs 50%) | Wajib pilih KLU + kota; cocokkan dengan KLU profil Coretax | Pasal 4–5 PER-17/PJ/2015 |
| 4 | KLU kedua tidak terdaftar di profil Coretax | Sistem bisa memakai norma KLU utama untuk seluruh bruto[8] | Peringatan bila ada >1 jenis usaha; anjurkan pemutakhiran KLU | Sekunder (alatpajak) |
| 5 | Memakai PP 55 untuk pekerjaan bebas (influencer, penerjemah, pengajar, perantara, dan lain-lain)[4] | Kurang bayar + bunga setelah koreksi | Klasifikator wajib berbasis daftar Pasal 56(4) PP 20/2026; perhatikan peralihan s.d. 2026 | PP 20/2026 |
| 6 | Mencampur penghasilan final dengan non-final, atau menghitung norma atas penghasilan final | Pajak ganda / salah lampiran | Pisahkan ledger final vs non-final | Pasal 3(2) PER-17/PJ/2015 |
| 7 | Tidak menggabung omzet seluruh sumber (termasuk pekerjaan bebas & luar negeri, serta pasangan) untuk uji Rp4,8 M[4] | Salah kelayakan PP 55/NPPN | Hitung omzet agregat otomatis | Pasal 58 PP 20/2026 |
| 8 | Status PTKP/tanggungan salah (mis. anak ke-4, status per awal tahun) | Kurang/lebih bayar | Kunci status per 1 Januari; maks. 3 tanggungan | Pasal 7 UU PPh |
| 9 | Suami-istri: NPWP gabung tapi NPPN istri tidak diberitahukan lewat akun suami;[48] PH/MT tanpa Lampiran 4 Bagian B | Norma tak berlaku; SPT tidak lengkap | Wizard status keluarga | Panduan NPPN DJP; formulir PER-11 |
| 10 | Mengkreditkan PPh tanpa bukti potong, atau menghapus bupot *prepopulated* | Koreksi; DJP mengirim email imbauan pembetulan ke 475.698 WP (DDTCNews, 11/11/2026) | Kredit hanya dari bupot bernomor; jangan hapus bupot sah | Berita DJP |
| 11 | Bupot sah ada tapi tidak dikreditkan | Kelebihan bayar riil | Checklist pencocokan bupot setelah Posting | — |
| 12 | Potongan PPh 21 bukan pegawai (2,5% bruto efektif) melebihi pajak terutang NPPN | **SPT lebih bayar** | Simulasi tengah tahun; jelaskan opsi pengembalian pendahuluan ≤ Rp100 juta | PMK 168/2023; PMK 39/2018 jo. 119/2024 |
| 13 | Lebih bayar memicu pemeriksaan (Pasal 17B)[12] | Proses panjang | Default ke "pengembalian pendahuluan" bila memenuhi; tampilkan konsekuensi | Formulir Induk G |
| 14 | Telat lapor | Denda **Rp100.000** (OP) | Pengingat; jangan andalkan relaksasi | Pasal 7 UU KUP; DJP[94] |
| 15 | Telat bayar PPh 29 | Bunga per bulan sesuai KMK bulanan (Pasal 9(2a)/(2b) KUP: **1,05%**/bulan untuk Desember 2026)[33] | Tabel bunga per bulan di paket aturan | KMK 57/MK/EF.2/2026 |
| 16 | Membuat kode billing manual untuk kurang bayar SPT | Setoran salah KAP / tidak terhubung SPT | Selalu billing dari tombol "Bayar dan Lapor" (411125-200 otomatis) | Sekunder (Pajakku) |
| 17 | Harta: nilai diisi harga pasar, bukan harga perolehan; harta tahun lalu hilang | Inkonsistensi data harta | Simpan daftar harta lintas tahun (kode, tahun & harga perolehan) | L1 Bagian A |
| 18 | PKP tidak dibulatkan ke bawah ribuan[10] | Selisih kecil | Fungsi pembulatan deterministik | Sekunder; pasal perlu verifikasi |
| 19 | Angsuran PPh 25 terlewat | STP + bunga | Hitung dari Induk H; jadwal setor bulanan | Pasal 25 UU PPh |
| 20 | Pembetulan setelah 1 Okt 2026 masih memakai logika "delta"[18] | Salah jumlah setor/restitusi | Paket aturan `amendment_mode: replace` sejak 2026-10-01 | PER-12/PJ/2026[19] |
| 21 | Passphrase lupa / kode otorisasi belum dibuat menjelang tenggat | Gagal tanda tangan | Checklist persiapan akun di Januari | Coretaxpedia |
| 22 | Istilah lama e-Filing (1770S, EFIN)[13][96] | Kebingungan | Glosarium "lama → Coretax" | PER-11/PJ/2025 |

---

## 8. Contoh Perhitungan (ILUSTRASI, bukan nasihat)

> Persentase norma memakai angka **sekunder** dari Bagian 2.3. Verifikasi ke Lampiran I resmi sebelum dipakai.

**Ilustrasi A — Desainer grafis lepas di Bandung, TK/0, NPPN diberitahukan, sebagian klien memotong PPh 21**
- Bruto TP 2026: Rp180.000.000 (KLU 74100, 10 ibu kota: 32%).[38] Klien korporat membayar Rp100.000.000 dan memotong PPh 21 bukan pegawai.
- Neto = 32% × 180.000.000 = **Rp57.600.000**.
- PKP = 57.600.000 − 54.000.000 = **Rp3.600.000**, sehingga PPh = 5% × 3.600.000 = **Rp180.000**.
- Kredit PPh 21 = 5% × 50% × 100.000.000 = **Rp2.500.000**. Angka ini disederhanakan: dengan asumsi tiap pembayaran kecil sehingga selalu di lapisan 5%.
- Hasil: **lebih bayar Rp2.320.000**. Pelajaran: pengguna NPPN bernorma rendah yang dipotong PPh 21 hampir pasti lebih bayar. Aplikasi harus menampilkan ini sejak awal dan menjelaskan Induk G.

**Ilustrasi B — Programmer lepas di kabupaten (daerah lain), K/1, tanpa bukti potong**
- Bruto Rp240.000.000 (KLU 62010: 50%), sehingga neto **Rp120.000.000**.[61]
- PTKP K/1 = Rp63.000.000, sehingga PKP **Rp57.000.000**, dan PPh = 5% × 57.000.000 = **Rp2.850.000**.
- Kredit pajak Rp0, sehingga **kurang bayar Rp2.850.000**. Bayar lewat "Bayar dan Lapor" (411125-200) **sebelum** SPT terkirim, paling lambat 31 Maret 2027.
- Angsuran PPh 25 TP 2027 (bila mengikuti Induk H.13a): 1/12 × 2.850.000 = **Rp237.500/bulan** (perlu verifikasi penerapan bagi WP NPPN).

**Ilustrasi C — Sama seperti B tetapi lupa pemberitahuan NPPN**
- Secara hukum ia WP pembukuan, sehingga neto = bruto − biaya sah yang dibuktikan. Bila biaya terdokumentasi Rp60.000.000, neto Rp180.000.000, PKP Rp117.000.000, dan PPh = 3.000.000 + 15% × 57.000.000 = **Rp11.550.000** (vs Rp2.850.000 dengan NPPN).
- Bila tidak ada pembukuan memadai, saat pemeriksaan DJP dapat menetapkan dengan norma Lampiran II PER-17/PJ/2015 (untuk pemeriksaan).[29][57][61]

**Ilustrasi D — Pemilik warung/jasa reparasi (bukan pekerjaan bebas), omzet Rp650.000.000, memakai PP 55**
- Omzet kumulatif s.d. Rp500.000.000 tidak dikenai pajak. PPh final = 0,5% × 150.000.000 = **Rp750.000**, disetor per bulan atas bagian omzet yang melewati Rp500 juta (penyetoran tanggal 15 bulan berikutnya, sekunder).[42]
- Di SPT dilaporkan di L3B Bagian A dan L2 Bagian A. Tidak masuk penghitungan Pasal 17 dan tidak memakai PTKP.

---

## 9. Implikasi untuk Desain Aplikasi (sesuai PRD)

### 9.1 Paket aturan berversi (rule pack) yang perlu dikodekan

Struktur yang disarankan: `rules/id-pph-op/{tahun_pajak}/v{n}.json` dengan `effective_from`, `source_refs[]`, dan `verification_status` (`official` / `secondary` / `unverified`) per nilai.

| Kunci | Nilai TP 2025 | Nilai TP 2026 | Sumber |
|---|---|---|---|
| `pasal17_brackets` | 60jt/250jt/500jt/5M; 5/15/25/30/35% | sama | UU HPP |
| `ptkp` | 54jt; +4,5jt kawin; +4,5jt/tanggungan (maks 3); +54jt istri gabung | sama | UU PPh Pasal 7 |
| `pkp_rounding` | floor ke 1.000 | sama | perlu verifikasi pasal |
| `nppn_threshold` | < 4.800.000.000 | sama | Pasal 14 UU PPh |
| `nppn_notice_deadline` | relaksasi (perlu verifikasi) | 31 Maret / 3 bln sejak terdaftar | Pasal 450 PMK 81/2024 |
| `nppn_rates[KLU][wilayah]` | Lampiran I PER-17/PJ/2015 | sama (belum ada pengganti) | resmi, harus diisi dari PDF |
| `pp55_rate` / `pp55_exempt_omzet` | 0,5% / 500jt | sama | PP 55/2022 Pasal 56, 60 |
| `pp55_time_limit_op` | diperpanjang via peralihan | dihapus (Pasal 59) | PP 20/2026 |
| `pp55_excluded_free_professions` | daftar PP 55 lama (peralihan) | daftar Pasal 56(4) PP 20/2026 | PP 20/2026 |
| `pp55_omzet_aggregation` | lama (hanya usaha final) | seluruh usaha + pekerjaan bebas + LN | Pasal 58 PP 20/2026 |
| `pph21_bukan_pegawai` | tarif17 × 50% × bruto, non-kumulatif | sama | PMK 168/2023 |
| `late_filing_fine_op` | 100.000 (dihapus s.d. 30/4/2026) | 100.000 | UU KUP Pasal 7; KEP-55/PJ/2026 |
| `interest_rates_monthly` | tabel KMK per bulan | tabel KMK per bulan | fiskal.kemenkeu.go.id |
| `refund_preliminary_op_max` | 100.000.000 | sama | PMK 39/2018 jo. 119/2024 |
| `kap_kjs` | 411125-200 (tahunan), 411125-100/101 (PPh 25) | sama | sekunder; cek KAP PP 55 (belum terverifikasi) |
| `coretax_form_map` | Induk + L1–L5 (PER-11/PJ/2025) | perlu cek perubahan lampiran PER-12/PJ/2026 | PER-11/12 |
| `amendment_mode` | delta s.d. 30/9/2026 | replace sejak 1/10/2026 | PER-12/PJ/2026[19] |

### 9.2 Data minimum yang wajib dicatat

1. **Profil per tahun:** status PTKP per 1 Januari, jumlah tanggungan (nama, NIK, tanggal lahir, hubungan), status suami-istri (gabung/PH/MT), KLU yang terdaftar, dan kota/wilayah kegiatan.
2. **Status NPPN:** tanggal dan nomor BPE pemberitahuan, plus tahun pajaknya.
3. **Pemasukan bruto:** tanggal, jumlah, sumber (nama/NPWP pemberi bila ada), KLU/jenis kegiatan, wilayah, kategori (pekerjaan bebas / usaha / final / bukan objek / luar negeri), dan tanda "ada bukti potong?".
4. **Bukti potong:** nomor, tanggal, NIK/NPWP pemotong, jenis (PPh 21/23/final), bruto, dan PPh dipotong.
5. **Pembayaran sendiri:** NTPN/tanggal/KAP-KJS (PPh 25, PPh final PP 55, PPh 29).
6. **Harta akhir tahun** (kode, deskripsi, tahun perolehan, **harga perolehan**) dan **utang** (kreditur, tahun, saldo), dibawa lintas tahun.
7. **Zakat/sumbangan wajib** beserta bukti lembaga resmi.
8. **Biaya** (opsional, berguna hanya untuk pembukuan atau keputusan skema tahun depan), termasuk bukti.

### 9.3 Yang tidak perlu diinput (prinsip privasi minimal)

- Rincian biaya harian bila pengguna memakai NPPN atau PP 55, karena tidak mempengaruhi pajak. Tetap tawarkan sebagai catatan opsional.
- Nomor rekening, kecuali bila meminta pengembalian pendahuluan.
- Kredensial Coretax (password/passphrase) tidak boleh disimpan aplikasi.
- Penghasilan bukan objek pajak secara rinci cukup dicatat totalnya per jenis (L2 Bagian B).
- **Tidak bisa dihilangkan:** Lampiran 1 Bagian A (harta) dan Bagian C (tanggungan) wajib bagi semua OP. Aplikasi tidak boleh menyarankan melewatinya.

### 9.4 Rekomendasi fitur

- **Peringatan per tanggal:** 1 Jan (buat kode otorisasi, cek KLU), 1–31 Mar (pemberitahuan NPPN tahun berjalan + lapor SPT tahun lalu), tanggal 15 tiap bulan (PPh 25 / PPh final), 1 Okt 2026 (mode pembetulan baru).
- **Simulasi lebih bayar** setiap kali bupot ditambahkan.
- **Keluaran "pos Coretax":** peta nilai ke Induk B/C/D/E/G/H/I dan L1-A/C/E, L2-A/B/C, L3B-A/C, L3A-4-A/B, L5, memakai istilah persis dari formulir PER-11/PJ/2025.
- **AI lokal** hanya menjelaskan, misalnya "mengapa saya lebih bayar". Angka selalu berasal dari mesin aturan deterministik dengan `rule_version`.

---

## 10. Status Verifikasi

### 10.1 Terverifikasi (sumber resmi)

- NPPN: syarat < Rp4,8 M, pemberitahuan 3 bulan pertama, WP baru, dianggap pembukuan bila tidak memberitahu (Pasal 450 PMK 81/2024, dikutip panduan pajak.go.id & Kring Pajak).[45][1][55] Menu Coretax AS.04-01 dan keluaran BPE (panduan pajak.go.id). Penutupan layanan setelah 31 Maret (pernyataan Direktur P2Humas DJP).
- PMK 1/2026 sebagai perubahan keempat PMK 81/2024, berlaku 22 Jan 2026 (JDIH Kemenkeu, JDIH BPK).
- PP 20/2026: tanggal berlaku, pokok perubahan Pasal 20A/56/57/58/59, ketentuan peralihan, dan contoh omzet (materi resmi DJP P2Humas, versi 20260605).
- Format SPT OP satu bentuk, pertanyaan Induk, lampiran wajib, dan opsi pengembalian (formulir resmi PER-11/PJ/2025 di pajak.go.id).[73]
- Menu Buat Konsep SPT, Posting, Bayar dan Lapor, Kode Otorisasi, SPT Dilaporkan, BPE (Coretaxpedia/artikel pajak.go.id).
- PTKP Rp54 juta & lapisan Pasal 17 (siaran pers DJP).
- KEP-55/PJ/2026 & tanggal 30 April 2026 (siaran pers DJP); TP 2025 tahun pertama via Coretax.
- Tarif bunga Desember 2026 (fiskal.kemenkeu.go.id, KMK 57/MK/EF.2/2026).
- Wilayah NPPN & norma dokter 50% (artikel DJP).

### 10.2 Perlu Verifikasi Lebih Lanjut

| Hal | Alasan | Sumber pantauan |
|---|---|---|
| Persentase norma per KLU (selain dokter) | PDF resmi Lampiran I gagal diakses; angka dari salinan sekunder | PDF Lampiran I PER-17/PJ/2015 di pajak.go.id |
| Norma untuk ojek/taksi daring, reparasi, konstruksi perorangan, eceran, penerjemah, makelar | Tidak ditemukan | Lampiran I resmi |
| Batas relaksasi NPPN TP 2025 (31 Des 2025 vs sebelum SPT) | Sumber sekunder berbeda | pajak.go.id, Kring Pajak |
| Apakah formulir SPT OP TP 2026 berubah (lampiran PER-12/PJ/2026) | Teks resmi belum dibaca; hanya sekunder | pajak.go.id/peraturan, JDIH |
| Nomor pasal 129A/129B PER-12/PJ/2026 | Hanya satu blog konsultan | Teks resmi PER-12/PJ/2026 |
| Pasal/ayat pembulatan PKP pasca-UU HPP | Belum dibaca dari teks UU | peraturan.bpk.go.id |
| Rincian Pasal 6 & 9 UU PPh | Ringkasan, teks belum diambil | peraturan.bpk.go.id |
| KAP-KJS PPh final PP 55 dan larangan billing manual 411125-200 | Hanya sekunder | Coretaxpedia "Kode Billing", manual Coretax |
| Status PER-2/PJ/2024 di era Coretax | Tidak diteliti | pajak.go.id/peraturan |
| Klasifikasi pengemudi daring/serabutan sebagai "usaha" vs "pekerjaan bebas" | Tidak ada penegasan resmi yang ditemukan | Coretaxpedia "Kegiatan Usaha…"/"Pekerjaan Bebas…" |
| Rumus angsuran PPh 25 bagi WP NPPN non-OPPT | Petunjuk pengisian belum dibaca rinci | Petunjuk pengisian PER-11/PJ/2025 |
| Perlakuan upah harian dari pemberi kerja non-pemotong (L1 Bagian D vs L3A-4) | Tidak ditemukan penegasan | Coretaxpedia, KPP |
| Relaksasi sanksi untuk TP 2026 | Belum ada pengumuman per 6 Des 2026 | Siaran pers DJP Feb–Mar 2027 |

---

## 11. Daftar Rujukan

**Resmi (pemerintah):**
- DJP – Panduan Pemberitahuan Penggunaan NPPN (layanan digital): https://pajak.go.id/panduan-layanan-pajak/konten/layanan-digital/2025/layanan-administrasi/pemberitahuan-penggunaan-nppn-dan-pembukuan-stelsel-kas/pemberitahuan-penggunaan-norma-penghitungan-penghasilan-neto-%28nppn%29
- DJP – Panduan Coretax Pemberitahuan Penggunaan NPPN (PDF v20260112): https://pajak.go.id/sites/default/files/2026-01/Panduan%20Coretax%20-%20Pemberitahuan%20Penggunaan%20NPPN%20-%20v20260112_3.pdf
- DJP – Formulir SPT Tahunan PPh OP (PER-11/PJ/2025): https://pajak.go.id/sites/default/files/2025-12/SPT%20Tahunan%20PPh%20OP_Kertas%202025.pdf
- DJP – Materi PP Nomor 20 Tahun 2026: https://www.pajak.go.id/sites/default/files/2026-06/Peraturan%20Pemerintah%20nomor%2020%20Tahun%202026.pdf
- DJP – Coretaxpedia: Lapor SPT tahunan orang pribadi: https://pajak.go.id/coretaxpedia/lapor-spt-tahunan-orang-pribadi
- DJP – Siapkan Akun Coretax-mu: https://www.pajak.go.id/en/node/118194
- DJP – 5 Langkah SPT Tahunan UMKM: https://pajak.go.id/en/node/119051
- DJP – Tiga Panduan Persiapkan Era Baru Pelaporan SPT Tahunan: https://www.pajak.go.id/en/node/119024
- DJP – Manfaatkan NPPN via Coretax bagi Profesi Khusus: https://pajak.go.id/en/node/119034
- DJP – Jangan Sampai Terlewat Pemberitahuan NPPN: https://www.pajak.go.id/index.php/en/node/114299
- DJP – KEP-55 dan Relaksasi SPT Tahunan OP: https://pajak.go.id/en/node/119611
- DJP – Siaran pers relaksasi SPT OP: https://pajak.go.id/id/siaran-pers/pemerintah-berikan-relaksasi-pelaporan-spt-tahunan-orang-pribadi-sanksi-administratif
- DJP – Siaran pers "Gaji Rp5 Juta Kini Kena Pajak?": https://pajak.go.id/id/siaran-pers/gaji-rp5-juta-kini-kena-pajak
- DJP – PMK 1 Tahun 2026 (halaman peraturan): https://www.pajak.go.id/id/peraturan/eml9wD71qK-1-tahun-2026
- DJP – Artikel skema "replace" (cuplikan): https://pajak.go.id/en/node/120654
- JDIH Kemenkeu – PMK 81/2024: https://jdih.kemenkeu.go.id/dok/pmk-81-tahun-2024
- JDIH Kemenkeu – PMK 1/2026: https://jdih.kemenkeu.go.id/dok/pmk-1-tahun-2026/summary
- JDIH BPK – PMK 1/2026: https://peraturan.bpk.go.id/Details/342160/pmk-no-1-tahun-2026
- JDIH BPK – PP 55/2022: https://peraturan.bpk.go.id/Details/233488/pp-no-55-tahun-2022
- BKF Kemenkeu – KMK Tarif Bunga: https://fiskal.kemenkeu.go.id/informasi-publik/kmk-tarif-bunga
- Kemenkeu – Opini PPYSTT: https://opini.kemenkeu.go.id/pages/read/punya-lebih-bayar-pajak-ppystt-solusinya
- Kring Pajak (akun resmi DJP) – NPPN: https://x.com/kring_pajak/status/2079832849985986840
- Kring Pajak – Pengembalian pendahuluan: https://x.com/kring_pajak/status/2033401031691030672

**Sekunder (pelengkap):**
- DDTCNews – Gunakan NPPN pada 2026: https://news.ddtc.co.id/berita/nasional/1816338/gunakan-nppn-pada-2026-wp-perlu-segera-sampaikan-pemberitahuan
- DDTCNews – Baru Ajukan NPPN Setelah 31 Maret: https://news.ddtc.co.id/berita/nasional/1818442/baru-ajukan-nppn-setelah-31-maret-wp-akan-dapat-notif-ini-di-coretax
- DDTCNews – Pakai NPPN, 2 Lampiran SPT: https://news.ddtc.co.id/berita/nasional/1816963/pakai-nppn-ini-2-lampiran-spt-tahunan-coretax-yang-perlu-diisi
- DDTCNews – Relaksasi SPT hanya 1 bulan: https://news.ddtc.co.id/berita/nasional/1818361/djp-ingatkan-wp-op-relaksasi-spt-tahunan-hanya-berlaku-1-bulan
- DDTCNews – Ketentuan peralihan PP 20/2026: https://news.ddtc.co.id/berita/nasional/1820041/soal-ketentuan-peralihan-djp-pph-final-umkm-tak-dibatasi-hingga-2026
- DDTCNews – Influencer tak bisa PPh final: https://news.ddtc.co.id/berita/nasional/1819907/influencer-tak-bisa-lagi-pakai-pph-final-djp-jelaskan-alasannya
- DDTCNews – DPP PPh 21 bukan pegawai: https://news.ddtc.co.id/berita/nasional/1815162/ingat-penghitungan-dpp-pph-21-atas-bukan-pegawai-tak-lagi-akumulatif
- DDTCNews – Tarif bunga Desember 2026: https://news.ddtc.co.id/data-alat/tarif-bunga/1824546/tarif-bunga-sanksi-pajak-desember-2026-naik-ini-rinciannya
- DDTCNews – PER-12/PJ/2026: https://news.ddtc.co.id/berita/download-peraturan/1822902/aturan-baru-bupot-dan-skema-replace-pembetulan-spt-unduh-di-sini
- Bisnis.com – Skema pembetulan replace: https://ekonomi.bisnis.com/read/20261001/259/2008769/djp-ubah-skema-pembetulan-spt-di-coretax-mulai-1-oktober-2026
- IKPI – PER-12/PJ/2026: https://ikpi.or.id/articles/mulai-1-oktober-per-12pj2026-ubah-ketentuan-pembetulan-spt-di-coretax
- IKPI – Keterlambatan SPT tak lagi ditoleransi: https://ikpi.or.id/articles/dirjen-pajak-ingatkan-wajib-pajak-keterlambatan-spt-tak-lagi-ditoleransi
- Inatax – PER-12/PJ/2026: https://www.inatax.co.id/article/resmi-berlaku-per-12-pj-2026-ubah-skema-pembetulan-spt-di-coretax
- Ortax – Bentuk SPT OP era Coretax: https://ortax.org/bentuk-spt-tahunan-pph-orang-pribadi-era-coretax
- Pajakku – Billing manual kurang bayar: https://pajakku.com/artikel/aturan-kode-billing-manual-kurang-bayar-spt
- Tipspajak – Salinan Lampiran I PER-17/PJ/2015: https://tipspajak.com/lampiran-i-per-17-pj-2015-daftar-persentase-norma-penghitungan-penghasilan-neto/
- Gadjian – Pajak freelance (norma 74100): https://www.gadjian.com/blog/2021/06/11/cara-menghitung-tarif-pajak-freelance/
- Alatpajak – NPPN 2026: https://blog.alatpajak.id/blog/nppn-norma-penghitungan-penghasilan-neto-cara-hitung
- Asatunews – Jumlah SPT per 14 April 2026: https://www.asatunews.co.id/relaksasi-spt-tahunan-orang-pribadi-2026

---

## Disclaimer

Dokumen ini adalah hasil riset untuk keperluan desain produk dan **bukan nasihat pajak profesional**. Aturan, formulir, dan menu Coretax dapat berubah. Angka yang ditandai "sekunder", "perlu verifikasi", atau "belum terverifikasi" tidak boleh dipakai dalam perhitungan produksi sebelum dicocokkan dengan teks resmi. Untuk kasus spesifik, konsultasikan dengan KPP tempat terdaftar, Kring Pajak 1500200, atau konsultan pajak terdaftar.

---

## Lampiran — Daftar Sumber Bernomor

Nomor di bawah sesuai tanda `[n]` di teks. Sumber pemerintah (pajak.go.id, kemenkeu.go.id, peraturan.bpk.go.id, akun resmi Kring Pajak) adalah sumber resmi; selebihnya sekunder.

1. https://x.com/kring_pajak/status/2079832849985986840
2. https://news.ddtc.co.id/berita/nasional/1819907/influencer-tak-bisa-lagi-pakai-pph-final-djp-jelaskan-alasannya
3. https://veritask.ai/id/artikel/peraturan-pemerintah-nomor-20-tahun-2026-terbit-pt-cv-kini-tidak-bisa-pakai-pph-final-umkm-0-5
4. https://www.pajak.go.id/sites/default/files/2026-06/Peraturan%20Pemerintah%20nomor%2020%20Tahun%202026.pdf
5. https://www.pajak.go.id/en/node/119950
6. https://www.online-pajak.com/tentang-pph-final/pph-final-umkm-2026-diperpanjang/
7. https://ortax.org/resmi-wp-op-dan-pt-perorangan-kini-bisa-pakai-tarif-0-5-persen-tanpa-batas-waktu
8. https://blog.alatpajak.id/blog/nppn-norma-penghitungan-penghasilan-neto-cara-hitung
9. https://norma.pajakpajakpajak.com/PER172015-NORMA.pdf
10. https://petunjuk.id/kalkulator-pajak-orang-pribadi/
11. https://news.ddtc.co.id/pph-pasal-21-bukan-pegawai-tidak-ada-lagi-skema-berkesinambungan-1799694
12. https://pajaknow.id/ketentuan-pengembalian-pendahuluan-pajak-dari-djp/
13. https://teropongmedia.id/khusus-2025-pemberitahuan-penggunaan-norma-nppn-masih-bisa-disampaikan/
14. https://jawapos.com/ekonomi/2604050090/sanksi-telat-lapor-spt-orang-pribadi-dihapus-wajib-pajak-diberi-waktu-hingga-30-april-2026
15. https://ortax.org/bebas-sanksi-spt-pph-op-2025-bisa-dilapor-sampai-april-2026
16. https://pajak.go.id/en/node/119611
17. https://cvsolusikita.com/problem-solving-coretax-2025/
18. https://ekonomi.bisnis.com/read/20261001/259/2008769/djp-ubah-skema-pembetulan-spt-di-coretax-mulai-1-oktober-2026
19. https://pajak.go.id/en/node/120654
20. https://www.inatax.co.id/article/resmi-berlaku-per-12-pj-2026-ubah-skema-pembetulan-spt-di-coretax
21. https://ikpi.or.id/pp-20-2026-beri-kepastian-bagi-wajib-pajak-yang-sudah-bayar-dan-lapor-pajak/
22. https://taxcenterpknstan.com/pp-20-2026/
23. https://opini.kemenkeu.go.id/pages/read/punya-lebih-bayar-pajak-ppystt-solusinya
24. https://www.wibowopajak.com/2026/01/pmk-nomor-1-tahun-2026-perubahan.html
25. https://idtax.or.id/pmk-1-2026-perubahan-coretax/
26. https://www.pajak.go.id/sites/default/files/2019-03/PER%20-%2017.PJ_.2015.pdf
27. https://datacenter.ortax.org/ortax/aturan/show/15783
28. https://pajak.go.id/en/node/119034
29. https://jogja.suaramerdeka.com/ekonomi/1816886973/download-per-17-pj-2015-pdf-lampiran-2-dan-3-apakah-masih-berlaku-ini-penjelasannya
30. https://ikpi.or.id/en/memahami-per-11-pj-2025-sebagai-panduan-pengisian-spt-tahunan-di-era-coretax/
31. https://ikpi.or.id/articles/mulai-1-oktober-per-12pj2026-ubah-ketentuan-pembetulan-spt-di-coretax
32. https://news.ddtc.co.id/berita/nasional/1815162/ingat-penghitungan-dpp-pph-21-atas-bukan-pegawai-tak-lagi-akumulatif
33. https://fiskal.kemenkeu.go.id/informasi-publik/kmk-tarif-bunga
34. https://x.com/kring_pajak/status/2033401031691030672
35. https://datacenter.ortax.org/ortax/aturan/show/26078
36. https://www.kja-rianasitawati.com/permohonan-nppn-dan-validasi-nik-via-coretax-menjelang-spt-tahunan-2025-2/
37. https://news.ddtc.co.id/literasi/kamus/1802754/update-2024-apa-itu-norma-penghitungan-penghasilan-neto-nppn
38. https://www.mas-software.com/blog/pajak-freelance-cara-menghitung
39. https://www.softwarepajak.net/news/151-seri-pph-norma-perhitungan-penghasilan-netto/
40. https://www.hukumonline.com/berita/a/i-yuk-i--pahami-cara-hitung-dan-prosedur-pajak-bagi-advokat-lt604f3d4f5323c/?page=2
41. https://pajakku.com/artikel/pengguna-nppn-harus-isi-dua-lampiran-ini-di-spt-tahunan-coretax
42. https://taalenta.id/blog/pp-20-2026-batas-waktu-tarif-pph-final-umkm/
43. https://perpajakan.ddtc.co.id/id/sumber-hukum/peraturan-pusat/peraturan-direktur-jenderal-pajak-per-17pj2015
44. https://www.pajak.go.id/id/peraturan/6GlV8o41oV-per-17-pj-2015
45. https://news.ddtc.co.id/berita/nasional/1816338/gunakan-nppn-pada-2026-wp-perlu-segera-sampaikan-pemberitahuan
46. https://ortax.org/penggunaan-nppn
47. https://www.linovhr.com/pajak-untuk-freelancer/
48. https://pajak.go.id/sites/default/files/2026-01/Panduan%20Coretax%20-%20Pemberitahuan%20Penggunaan%20NPPN%20-%20v20260112_3.pdf
49. https://www.wibowopajak.com/2012/02/norma-penghitungan-neto-bagi-wajib.html
50. https://www.neraca.co.id/article/230215/mudahnya-pemberitahuan-penggunaan-nppn-di-coretax
51. https://news.ddtc.co.id/berita/nasional/1818442/baru-ajukan-nppn-setelah-31-maret-wp-akan-dapat-notif-ini-di-coretax
52. https://www.kompasiana.com/anda09/699582dfed641576cd4935d3/langkah-simpel-pengajuan-nppn-di-coretax
53. https://muc.co.id/en/article/nppn-determines-the-tax-scheme-for-individual-taxpayers-do-not-miss-the-31-march-reporting-deadline
54. https://pajakku.com/tax-guide/per-dirjen-pjk/per-17-pj-2015/
55. https://pajak.go.id/panduan-layanan-pajak/konten/layanan-digital/2025/layanan-administrasi/pemberitahuan-penggunaan-nppn-dan-pembukuan-stelsel-kas/pemberitahuan-penggunaan-norma-penghitungan-penghasilan-neto-%28nppn%29
56. https://siaran-berita.com/penyampaian-norma-perhitungan-penghasilan-neto-era-coretax-ketentuan-dan-prosedur-bagi-wajib-pajak/
57. https://adminlv.pajak101.com/storage/chapter/20240131143118-NPPN.pdf
58. https://www.pajak.com/pajak/macam-objek-pajak-penghasilan-profesi-dokter/
59. https://birokonsultanpajak.com/perhitungan-norma-pajak/
60. https://www.gadjian.com/blog/2021/06/11/cara-menghitung-tarif-pajak-freelance/
61. https://josuamarcelc.com/pajak-untuk-programmer-freelance/
62. https://en.desent.io/pajak-freelancer-indonesia
63. https://id.scribd.com/doc/311799241/Lampiran-1-PER-17-PJ-2015
64. https://tipspajak.com/lampiran-i-per-17-pj-2015-daftar-persentase-norma-penghitungan-penghasilan-neto/
65. https://www.academia.edu/27493061/Klasifikasi_Baku_Lapangan_Usaha_Indonesia_2015_pdf
66. https://news.ddtc.co.id/berita/nasional/1806532/bagaimana-ketentuan-pph-atas-komisi-untuk-mitra-bisnis-mlm
67. https://news.ddtc.co.id/berita/nasional/1816963/pakai-nppn-ini-2-lampiran-spt-tahunan-coretax-yang-perlu-diisi
68. https://legalmp.id/artikel/pajak/pajak-penghasilan-orang-pribadi-tarif-dan-cara-menghitungnya/
69. https://balipajak.com/tarif-pph-21/
70. https://www.sipajak.com/post/hitung-pkp-dengan-tepat-agar-terhindar-dari-denda-cocok-untuk-kamu-yang-takut-salah-pajak
71. https://www.pajak.go.id/en/node/119024
72. https://akuprim.com/bentuk-spt-tahunan-pph-orang-pribadi-era-coretax/
73. https://pajak.go.id/sites/default/files/2025-12/SPT%20Tahunan%20PPh%20OP_Kertas%202025.pdf
74. https://pajak.go.id/en/node/119051
75. https://panduankeuangan.id/pajak/cara-lapor-spt-coretax
76. https://pajak.go.id/id/siaran-pers/gaji-rp5-juta-kini-kena-pajak
77. https://www.gadjian.com/blog/2022/08/10/tarif-pajak-pph-21-tahun-2022/
78. https://ppak.co.id/artikel/ketentuan-baru-pajak-penghasilan-wajib-pajak-orang-pribadi-dan-badan
79. https://justisio.com/blog/PP-20-2026
80. https://vokasi.unair.ac.id/pph-final-umkm-tanpa-batas-waktu-adilkah-pp-20-2026/
81. https://tipspajak.com/pp-20-tahun-2026-tarif-pph-final-umkm-05-kini-permanen-tapi-pesertanya-dipersempit/
82. https://news.ddtc.co.id/berita/nasional/1819741/akhirnya-aturan-baru-soal-pph-final-umkm-05-persen-resmi-terbit
83. https://news.ddtc.co.id/berita/nasional/1820041/soal-ketentuan-peralihan-djp-pph-final-umkm-tak-dibatasi-hingga-2026
84. https://www.krjogja.com/yogyakarta/1247412266/pp-202026-dan-nasib-umkm
85. https://perbanas.org/uploads/pustaka/1707991229-2.%20RSM%20Indonesia%20Tax%20Update%20PMK%20168_%2012%20Februari%202024.pdf
86. https://sfconsulting.co.id/sf/?id=20065&mod=berita&page=show
87. https://www.ptgasi.co.id/petunjuk_pelaksanaan_pemotongan_pajak_atas_penghasilan_sehubungan_dengan_pekerjaan_jasa_atau_kegiatan_orang_pribadi/
88. https://idtax.or.id/coretax-2026-setelah-masa-transisi/
89. https://www.pajak.go.id/id/peraturan/eml9wD71qK-1-tahun-2026
90. https://pajakku.com/artikel/cara-membuat-kode-billing-secara-mandiri-di-coretax-djp
91. https://ptpsi.com/wp-content/uploads/2025/02/BOOK-KAP-dan-KJS-Era-Coretax.pdf
92. https://ideatax.id/id/articles/perdirjen-pajak-nomor-11-tahun-2025
93. https://tipspajak.com/format-dan-petunjuk-pengisian-spt-tahunan-orang-pribadi-2025-di-coretax/
94. https://www.online-pajak.com/pajak/lapor-spt-tahunan-pribadi-nihil-di-coretax
95. https://amartha.com/blog/keuangan-gaya-hidup/spt-tahunan-pengertian-batas-waktu-dan-cara-lapor-di-coretax
96. https://taxtime.id/lapor-spt-2026-lewat-coretax-djp-efin-tidak-dipakai-lagi-data-makin-prepopulasi/
97. https://www.pajak.go.id/en/node/118194
98. https://www.asatunews.co.id/cara-lapor-spt-tahunan-coretax
99. https://desakarangbendo.id/berita-ekonomi-bisnis/201045931/cara-lapor-spt-tahunan-orang-pribadi-di-coretax-2026-panduan-lengkap-dari-login-sampai-dapat-bpe/
100. https://pajak.go.id/coretaxpedia/lapor-spt-tahunan-orang-pribadi
