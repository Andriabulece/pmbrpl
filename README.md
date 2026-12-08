# PMB RPL

Layanan API pendaftaran mahasiswa baru Fakultas RPL dengan kontrol akses
berbasis peran (RBAC) dan cakupan program studi. Stack: Go (Gin, sqlx) dan
MySQL/MariaDB.

## Menjalankan

1. Buat database MySQL:

   ```sql
   CREATE DATABASE pmbrpl CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
   ```

2. Salin `.env.example` menjadi `.env`, isi kredensial database dan `JWT_SECRET`.
3. Jalankan:

   ```bash
   go run ./cmd/rpl
   ```

   Migrasi berjalan otomatis saat startup. Superadmin pertama dibuat dari
   `SUPERADMIN_USERNAME` / `SUPERADMIN_PASSWORD` hanya jika tabel `user` kosong.
4. Cek kesehatan: `GET http://localhost:8080/health`.

## Struktur database

Skema ada di `internal/database/migrations` dan dijalankan otomatis dengan
pencatatan versi di tabel `schema_migrations`.

| Tabel | Fungsi |
| --- | --- |
| `user` | Akun login (password bcrypt) |
| `hak_akses` | Daftar peran dan level hierarki |
| `permission` | Daftar izin `resource:action` |
| `hak_akses_permission` | Matriks izin per peran |
| `user_hak_akses` | Penugasan peran ke user + cakupan prodi |
| `program_studi` | IP, HI, MIP, MHI, S3IP |
| `pendaftaran` | Formulir mahasiswa baru (satu per user) |
| `assesmen` | Penilaian oleh dosen/ka_prodi |
| `pengalaman_kerja` | Riwayat kerja pelamar |
| `berkas` | Metadata file unggahan (file fisik di `UPLOAD_DIR`) |

Relasi utama:

- `user` 1..n `user_hak_akses` n..1 `hak_akses`
- `hak_akses` n..n `permission`
- `user` 1..1 `pendaftaran` n..1 `program_studi`
- `pendaftaran` 1..n `assesmen`, `pengalaman_kerja`, `berkas`

## RBAC

Peran: `superadmin`, `admin`, `dekan`, `wakil_dekan`, `ka_bagtu`, `keuangan`,
`ka_prodi`, `staft_prodi`, `dosen`, `mahasiswa`.

Matriks izin ada di `0002_seed_rbac.sql`. Cakupan data ditentukan oleh peran:

| Peran | Cakupan data pendaftaran |
| --- | --- |
| `superadmin`, `admin`, `dekan`, `wakil_dekan`, `ka_bagtu`, `keuangan` | Semua prodi |
| `ka_prodi`, `staft_prodi`, `dosen` | Hanya prodi yang ditugaskan di `user_hak_akses.prodi_id` |
| `mahasiswa` | Hanya data miliknya sendiri |

Contoh pemberian peran ter-scope:

```sql
INSERT INTO user_hak_akses (user_id, hak_akses_id, prodi_id)
SELECT 5, id, (SELECT id FROM program_studi WHERE code = 'IP')
FROM hak_akses WHERE code = 'ka_prodi';
```

## Endpoint utama

Autentikasi memakai `Authorization: Bearer <token>` (cookie `token` juga
diterima).

| Method | Path | Keterangan |
| --- | --- | --- |
| POST | `/api/v1/auth/register` | Registrasi akun mahasiswa |
| POST | `/api/v1/auth/login` | Login, mengembalikan JWT |
| GET | `/api/v1/auth/me` | Profil + permission efektif |
| POST | `/api/v1/auth/logout` | Hapus cookie token |
| GET | `/api/v1/program-studi` | Daftar prodi |
| GET/POST | `/api/v1/me/pendaftaran` | Lihat/simpan formulir sendiri |
| POST | `/api/v1/me/pendaftaran/submit` | Ajukan pendaftaran |
| POST/DELETE | `/api/v1/me/pengalaman`, `/api/v1/me/pengalaman/:id` | Riwayat kerja sendiri |
| GET | `/api/v1/pendaftaran` | Daftar (otomatis terfilter cakupan) |
| GET | `/api/v1/pendaftaran/:id` | Detail |
| PATCH | `/api/v1/pendaftaran/:id/status` | Verifikasi/ubah status |
| GET/POST | `/api/v1/pendaftaran/:id/assesmen` | Asesmen |
| GET | `/api/v1/pendaftaran/:id/pengalaman` | Pengalaman kerja |
| GET/POST | `/api/v1/pendaftaran/:id/berkas` | Daftar/unggah berkas |
| GET | `/api/v1/berkas/:id/download` | Unduh berkas (dengan otorisasi) |
| PATCH | `/api/v1/berkas/:id/verify` | Verifikasi berkas |

Upload memakai `multipart/form-data` dengan field `jenis` dan `berkas`. Jenis
yang diterima: `ijazah_sma`, `tn_sma`, `ijazah_d3s1s2`, `tn_d3s1s2`,
`ijazah_akmil`, `tn_ijazah_akmil`, `ktp`, `kk`, `sk`, `akte_lahir`, `npwp`,
`pendukung`, `bukti_bayar`. Tipe file: pdf/jpg/jpeg/png, maksimal `MAX_UPLOAD_MB`.

Saat submit, berkas minimum yang harus ada: `ktp`, `kk`, `ijazah_sma`,
`tn_sma`, `bukti_bayar`.

## Catatan

- Field `assesmen` belum dirinci pada issue. Kolom saat ini: `nama_assesmen`,
  `nilai`, `catatan`, `dinilai_oleh` (placeholder yang mudah ditambah).
- `tn_*` diasumsikan transkrip nilai.
- Password disimpan sebagai hash bcrypt; kredensial hanya dari environment.

## Pengujian

```bash
go test ./...
```

Tes mencakup aturan cakupan RBAC, validasi formulir, serta konsistensi file
migrasi.
