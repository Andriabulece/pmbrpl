export const ROLE = {
  MAHASISWA: "mahasiswa",
  DOSEN: "dosen",
  KA_PRODI: "ka_prodi",
  ADMIN: "admin",
  SUPERADMIN: "superadmin",
}

export const STATUS_PENDAFTARAN = {
  DRAFT: "draft",
  DIAJUKAN: "diajukan",
  DIVERIFIKASI: "diverifikasi",
  DITERIMA: "diterima",
  DITOLAK: "ditolak",
}

export const STATUS_LABEL = {
  draft: "Draft",
  diajukan: "Diajukan",
  diverifikasi: "Diverifikasi",
  diterima: "Diterima",
  ditolak: "Ditolak",
}

export const STATUS_COLOR = {
  draft: "bg-gray-100 text-gray-800",
  diajukan: "bg-blue-100 text-blue-800",
  diverifikasi: "bg-yellow-100 text-yellow-800",
  diterima: "bg-green-100 text-green-800",
  ditolak: "bg-red-100 text-red-800",
}

export const PROGRAM_STUDI = [
  { kode: "IP", nama: "Informatika" },
  { kode: "HI", nama: "Sistem Informasi" },
  { kode: "MIP", nama: "Magister Informatika" },
  { kode: "MHI", nama: "Magister Sistem Informasi" },
  { kode: "S3IP", nama: "Doktor Informatika" },
]

// Mengikuti jenis berkas wajib backend agar pendaftaran bisa diajukan.
export const BERKAS_JENIS = ["ktp", "kk", "ijazah_sma", "tn_sma", "bukti_bayar"]
