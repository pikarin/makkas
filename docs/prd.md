# Product Requirements Document (PRD)
## Nama Produk (Draf): Asisten Pajak Pribadi Lokal WNI (Fokus Pekerja Serabutan & Upah Non-Resmi)

---

### 1. Ringkasan Eksekutif & Tujuan Utama
Produk ini adalah aplikasi bantu pelaporan pajak penghasilan (PPh) orang pribadi WNI yang berjalan **100% lokal di perangkat pengguna**, dirancang khusus untuk **pekerja serabutan atau penerima upah non-resmi/bruto** yang mengurus kewajiban pajaknya sendiri.

Tujuan utamanya:
1. Membantu pengguna melaporkan pajak sesuai aturan perpajakan Indonesia dan sistem **Coretax** secara akurat tanpa salah hitung atau kelebihan bayar (mengingat kelebihan bayar tidak mudah/tidak kembali).
2. Menjaga **privasi mutlak**: tidak ada pengiriman data keuangan pribadi/mentah ke server pihak ketiga, tanpa mengunggah dokumen mentah sensitif yang tidak perlu, dan hanya melaporkan bagian minimal yang memang diwajibkan.
3. Memberikan pengalaman yang **sangat mudah dipahami orang awam**, namun menghasilkan rekap, kertas kerja, dan panduan yang rapi, konsisten, serta terdokumentasi kuat.

---

### 2. Target Pengguna & Cakupan MVP
* **Cakupan MVP:** 1 pengguna (single-user) di perangkat pribadinya sendiri.
* **Profil Pengguna Utama:** WNI yang bekerja serabutan / lepas / menerima upah bruto non-resmi tanpa bukti potong resmi dari pemberi kerja, di mana seluruh proses hitung, bayar, dan lapor berada di tangan pribadi.
* **Prinsip Penyaringan Data:** Memilah mana yang *wajib* dicatat/dilaporkan dan mana yang *tidak perlu* diinput/diungkapkan agar terhindar dari pelaporan berlebih atau jebakan administrasi.

---

### 3. Prinsip Utama Produk
1. **Privasi 100% Lokal:** Seluruh data transaksi, biaya, riwayat tahunan, dan hasil perhitungan disimpan di penyimpanan/database lokal milik pengguna (bukan server eksternal), dilengkapi fitur ekspor/impor cadangan terenkripsi.
2. **Simpel & Mudah Dipakai:** Mudah diakses lewat browser/aplikasi web lokal (PWA/lokal tanpa kerumitan infrastruktur seperti Docker di tahap awal), menggunakan bahasa sehari-hari untuk orang awam.
3. **Akurat & Anti-Jebakan:** Perhitungan angka dan aturan wajib menggunakan logika/aturan deterministik yang jelas, menyoroti potensi *gotchas* (jebakan/perubahan aturan/ketidaksesuaian antar-periode).
4. **Asisten AI Lokal (Opsional):** Menggunakan model ringan lokal (seperti keluarga model Gemma) untuk tanya-jawab bahasa awam, penjelasan istilah/aturan, dan deteksi peringatan dini—tanpa mengambil alih rumus hitung angka pajak.

---

### 4. Fitur Utama (MVP)

#### A. Tanya-Jawab Terarah & Penyaring Wajib/Tidak Wajib
* Alur wawancara langkah demi langkah dengan bahasa awam untuk menggali sumber penghasilan bruto, biaya terkait pekerjaan, dan kewajiban pelaporan.
* Memberikan penjelasan yang jelas mengenai pos mana yang wajib diproses dan pos mana yang tidak perlu dilaporkan.

#### B. Pencatatan Pemasukan Bruto & Biaya Kerja Sah
* Pencatatan pemasukan bruto non-resmi/serabutan.
* Pencatatan pengeluaran/biaya terkait pekerjaan yang sah untuk menekan dasar pengenaan pajak secara legal, lengkap dengan catatan bukti/keterangan pendukung.

#### C. Riwayat Lintas Periode/Tahun & Peringatan *Gotchas*
* Penyimpanan data dan rekap terpisah per tahun pajak (misalnya 2026, 2027, dst.) namun saling terhubung sebagai riwayat.
* Memberikan peringatan dini (*gotchas*) saat memasuki periode berikutnya (misalnya perubahan aturan/tarif/batas/skema, perbedaan pos Coretax antar-tahun, atau catatan tahun lalu yang perlu dirapikan).

#### D. Keluaran Akhir (3 Paket Utama)
1. **Panduan Langkah & Pos Coretax:** Urutan langkah praktis, nama bagian/pos di Coretax, dan nilai yang perlu diisikan oleh pengguna secara mandiri.
2. **Kertas Kerja & Rekap Perhitungan:** Rincian penghasilan bruto, pengurang/biaya yang diterapkan, dasar pengenaan pajak, dan hasil akhir yang mudah dibaca.
3. **Paket Catatan Bukti Pendukung:** Ringkasan daftar transaksi/biaya, keterangan bukti, dan rujukan aturan yang dipakai sebagai pegangan dokumentasi.

#### E. Asisten AI Lokal (Modul Opsional)
* Berjalan penuh secara lokal di perangkat pengguna (menggunakan model ringan seperti Gemma).
* Membantu menjelaskan aturan pajak, menjawab pertanyaan awam, dan memberi saran/peringatan berbasis konteks catatan lokal tanpa mengirim data ke luar.
* Dapat dinonaktifkan/dilewati agar aplikasi inti tetap ringan di perangkat berspesifikasi terbatas.

#### F. Pembaruan Paket Aturan Berkala (Satu Arah)
* Aplikasi dapat mengunduh pembaruan paket aturan, tarif, dan pemetaan panduan Coretax secara berkala (otomatis atau manual via tombol cek pembaruan).
* Proses berjalan satu arah (mengunduh aturan) tanpa mengirimkan data pribadi pengguna.

---

### 5. Fitur Lanjutan (Pasca-MVP / Opsional)
* **Asisten Browser Lokal (Semi-Otomatis):** Ekstensi atau alat lokal di browser pengguna yang membantu mengarahkan/mengisi *field* di Coretax dengan konfirmasi pengguna (dirancang sebagai fitur opsional setelah alur inti stabil).
* Dukungan skenario profil yang lebih luas di luar fokus awal pekerja serabutan/upah bruto.

---

### 6. Kebutuhan Teknis & Keamanan Data (Tingkat Tinggi)
* **Arsitektur:** Aplikasi web lokal / PWA dengan penyimpanan database lokal di perangkat pengguna; menghindari ketergantungan pada Docker di tahap awal agar mudah digunakan.
* **Cadangan & Pemulihan:** Fitur ekspor/impor file cadangan terenkripsi (dilindungi kata sandi) agar data tidak hilang akibat pembersihan browser atau pergantian perangkat.
* **Pemisahan Logika:** Logika perhitungan pajak terpisah dari model AI lokal untuk menjaga keandalan angka.

---

### 7. Risiko & Mitigasi
* **Perubahan Aturan / Tampilan Coretax:** Mitigasi dengan paket aturan terpisah yang dapat diperbarui berkala serta penanda versi aturan pada setiap kertas kerja.
* **Keterbatasan Perangkat untuk AI Lokal:** Mitigasi dengan menjadikan modul AI lokal opsional dan menggunakan model ringan.
* **Ketidaklengkapan Bukti Transaksi Pengguna:** Mitigasi dengan checklist kelengkapan catatan bukti dan peringatan *gotchas* sejak awal periode.