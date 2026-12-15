# ISSUE — Aplikasi PMB RPL: Bug & Langkah Perbaikan

Dokumen ini berisi hasil verifikasi saat aplikasi dijalankan secara lokal (backend Go port 8081 + frontend Vite port 5173), daftar bug/error yang ditemukan, dan langkah-langkah perbaikan untuk pelaksana (junior programmer / agen AI).

## 1. Kondisi Saat Aplikasi Dijalankan

| Komponen | Status | Keterangan |
|---|---|---|
| Backend Go (`rpl.exe` port 8081) | ✅ Berjalan | Semua route terdaftar: auth, program-studi, pendaftaran, berkas, asesmen, pengalaman, health |
| Database MySQL `pmbrpl` (port 3306) | ✅ Tersedia | Data seed masih ada dari sesi sebelumnya |
| Frontend Vite (`npm run dev` port 5173) | ✅ Berjalan | Siap diakses di http://localhost:5173 |
| Login `mhs_budi` / `Password#123` | ✅ Sukses | Token diterima, role mahasiswa |

Akun contoh (semua password `Password#123`):
- `mhs_budi` — mahasiswa, prodi IP
- `dosen_ip` — dosen, prodi IP
- `admin` — admin
- `ka_prodi_ip` — ka_prodi, prodi IP

## 2. Bug / Error yang Ditemukan

### Bug A — Dosen tidak bisa mengubah status & verifikasi berkas (403)

**Simptom:** Saat login sebagai dosen (`dosen_ip`) dan membuka detail pendaftaran, klik tombol `Ubah Status` atau `Verifikasi` → backend menanggapi `403 {"error":"akses ditolak"}`, Alert error tampil di UI.

**Penyebab:** Akun dosen tidak memiliki izin `pendaftaran:review` dan `berkas:verify` di data RBAC (`0002_seed_rbac.sql`). Dosen hanya punya `pendaftaran:read`, `berkas:read`, `assesmen:create/read`, `pengalaman:read`.

**Langkah perbaikan:**
1. Buka `internal/database/migrations/0002_seed_rbac.sql`.
2. Cari baris penugasan izin untuk hak akses `dosen`.
3. Tambahkan permission `pendaftaran:review` dan `berkas:verify` ke role `dosen` (sesuaikan dengan kebutuhan bisnis, konfirmasi koordinator terlebih dahulu).
4. Jalankan ulang seed (`go run ./cmd/seed`) dan verifikasi tombol `Ubah Status` / `Verifikasi` sudah bisa digunakan dosen.

### Bug B — `/admin/users` menampilkan Alert error 404

**Simptom:** Login admin, buka halaman `/admin/users` → judul "Manajemen Pengguna" tampil, lalu Alert error: "Gagal memuat daftar pengguna."

**Penyebab:** Backend tidak menyediakan endpoint `GET /users` di router (`internal/handler/router.go` tidak ada route `/users`).

**Langkah perbaikan (pilih salah satu):**
- Opsi 1 (sederhana): Ubah halaman `ManajemenUserPage.jsx` agar tidak memanggil endpoint yang tidak ada, atau tampilkan pesan "Endpoint belum tersedia."
- Opsi 2 (lengkap): Tambahkan endpoint `GET /users` di `router.go` + handler di `internal/handler/user.go`, lalu sambungkan ke `listUsers` di `web/src/api/adminApi.js`.

### Bug C — Superadmin tidak terbentuk di DB yang sudah berisi user

**Simptom:** Akun `superadmin` (dari env `SUPERADMIN_USERNAME`) tidak bisa login, meskipun sudah di-set di `.env`.

**Penyebab:** Logika pembuatan superadmin hanya berjalan jika tabel `user` kosong. Karena DB sudah berisi user dari seed, superadmin tidak dibuat otomatis.

**Langkah perbaikan:**
- Untuk pengujian lokal: gunakan akun `admin` untuk peran admin, bukan `superadmin`.
- Untuk produksi: ubah logika seed sehingga superadmin selalu dicek/dibuat jika belum ada, terlepas dari apakah tabel user kosong.

### Bug D — Field `program_studi` dikirim sebagai field top-level `prodi`

**Simptom:** Response login dan `/auth/me` mengirim kode prodi sebagai field `prodi`, bukan di dalam objek `user`.

**Status:** Sudah ditangani di `web/src/context/AuthContext.jsx` (`normalizeUser` membaca `data.prodi`). Tidak perlu perubahan lagi, kecuali ada halaman lain yang mengasumsikan `user.program_studi`.

### Bug E — Tailwind config customisasi gagal build

**Simptom:** Menambahkan `theme.extend.colors` dll. di `web/tailwind.config.js` menyebabkan `npm run build` gagal dengan error parse PostCSS/sucrase.

**Penyebab:** Versi Tailwind/PostCSS yang terpasang tidak mengenali customisasi warna sebagai string class (misal `"bg-blue-500"`).

**Langkah perbaikan:** Kembalikan `web/tailwind.config.js` ke keadaan default (hanya `content` dan `theme: {}`). Desain konsistensi dilakukan melalui komponen UI (`Button`, `Badge`, `Card`) dan konstanta `STATUS_COLOR` / `STATUS_LABEL` di `web/src/utils/constants.js`, bukan melalui Tailwind config.

## 3. Verifikasi yang Sudah Lolos

- **E2E alur lengkap:** 18/18 langkah lolos (register → formulir → unggah 5 berkas → ajukan → login dosen → detail → asesmen → ubah status → verifikasi berkas → mahasiswa cek status & asesmen).
- **Tabel route per role:** 56/56 sel lolos (tamu, mahasiswa, dosen, admin × 14 URL), termasuk halaman 404.
- **Token salah:** `/me` dengan token `sampah` diarahkan ke `/login`.
- **Build & lint:** `npm run build` sukses (exit 0), `npm run lint` tanpa error baru (hanya warning lama).
- **NavBar + BackButton (L1–L3):** Sudah diimplementasi dan PR-nya dibuat (#10, #11, #12).

## 4. Langkah Perbaikan (Checklist untuk Pelaksana)

- [ ] **Perbaikan Bug A:** Tambah izin `pendaftaran:review` dan `berkas:verify` ke role dosen di `0002_seed_rbac.sql`, lalu re-seed dan uji tombol Ubah Status / Verifikasi.
- [ ] **Perbaikan Bug B:** Atau hilangkan pemanggilan endpoint `/users` di `ManajemenUserPage.jsx`, atau tambahkan endpoint `GET /users` di backend.
- [ ] **Perbaikan Bug C:** Ubah logika pembuatan superadmin atau gunakan akun `admin` untuk pengujian peran admin.
- [ ] **Verifikasi Bug D:** Pastikan semua halaman membaca `user.program_studi` (sudah di-normalisasi di AuthContext).
- [ ] **Hindari Bug E:** Jangan memodifikasi `tailwind.config.js` dengan custom warna; gunakan konstanta di `constants.js` dan komponen UI yang sudah ada.
- [ ] **Uji ulang setelah perbaikan:** `npm run build`, `npm run lint`, lalu jalankan ulang E2E alur lengkap.
- [ ] **Commit & PR:** Commit perbaikan di branch terpisah, buat PR ke `main` dengan judul sesuai isi perbaikan.

## 5. Catatan untuk Junior Programmer / Agen AI

- Jangan mengubah fungsi yang sudah bekerja hanya untuk desain.
- Gunakan komponen yang sudah ada (`Button`, `Card`, `NavBar`, `BackButton`) daripada membuat baru dari nol.
- Selalu uji per role (mahasiswa, dosen, admin) setelah perubahan.
- Jangan commit file yang bukan milik tugas: `AGENTS.md`, `SKILL.md`, `cmd/seed/`, `storage/`, `web/node_modules/`, `web/dist/`, `web/.env`.
- Simpan setiap perbaikan di commit terpisah dengan pesan yang jelas, lalu buat PR ke `main`.
