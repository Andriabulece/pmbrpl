# Frontend PMB RPL

Antarmuka web untuk layanan pendaftaran mahasiswa baru Fakultas RPL. Dibangun
dengan React, Vite, Tailwind CSS, React Router, React Hook Form, dan Zod.

## Prasyarat

- Node.js 20+ dan npm
- Backend Go PMB RPL berjalan (default `http://localhost:8080`)

## Konfigurasi

Salin `web/.env.example` menjadi `web/.env`, lalu sesuaikan alamat backend:

```bash
cp .env.example .env
```

| Variabel | Contoh | Keterangan |
| --- | --- | --- |
| `VITE_API_BASE_URL` | `/api/v1` | Base URL API backend Go, termasuk prefix `/api/v1`. Bila tidak diisi, frontend memakai `/api/v1`. Saat `npm run dev`, request `/api` diteruskan oleh proxy Vite ke `VITE_API_PROXY_TARGET` sehingga tidak terkena CORS. Jika memakai URL absolut (mis. `http://localhost:8080/api/v1`), backend harus mengizinkan CORS origin frontend. |
| `VITE_API_PROXY_TARGET` | `http://localhost:8080` | Alamat backend Go yang dipakai proxy Vite saat pengembangan. Tidak berpengaruh pada hasil `npm run build`. |

## Menjalankan

Jalankan dari folder `web/`:

```bash
npm install
npm run dev
```

Vite menampilkan alamat pengembangan (default `http://localhost:5173`).

## Build produksi

```bash
npm run build
```

Hasil build berada di `web/dist/` (tidak ikut ter-commit). Untuk mencoba hasil
build secara lokal:

```bash
npm run preview
```

## Peran dan halaman

- Tamu: `/`, `/program-studi`, `/login`, `/register`.
- Mahasiswa: `/me`, `/me/pendaftaran`, `/me/pengalaman`, `/me/asesmen`, `/me/berkas`.
- Dosen/ka_prodi dan admin/superadmin: `/pendaftaran`, `/pendaftaran/:id`,
  `/pendaftaran/:id/asesmen`.
- Admin/superadmin: `/admin/users`.
