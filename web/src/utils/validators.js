import { z } from "zod"
import { PROGRAM_STUDI } from "./constants"

const PROGRAM_STUDI_CODES = PROGRAM_STUDI.map((prodi) => prodi.kode)

export const loginSchema = z.object({
  username: z.string().min(1, "Username wajib diisi"),
  password: z.string().min(1, "Kata sandi wajib diisi"),
})

export const registerSchema = z.object({
  nama_lengkap: z.string().min(1, "Nama wajib diisi"),
  username: z
    .string()
    .min(3, "Username minimal 3 karakter")
    .max(50, "Username maksimal 50 karakter")
    .regex(/^\S+$/, "Username tidak boleh mengandung spasi"),
  email: z.string().email("Email tidak valid"),
  password: z.string().min(8, "Kata sandi minimal 8 karakter"),
})

export const pendaftaranSchema = z.object({
  nama_lengkap: z.string().min(1, "Nama lengkap wajib diisi"),
  nama_ibu_kandung: z.string().min(1, "Nama ibu kandung wajib diisi"),
  nik_noktp: z.string().regex(/^\d{16}$/, "NIK harus 16 digit angka"),
  tempat_lahir: z.string().min(1, "Tempat lahir wajib diisi"),
  tanggal_lahir: z.string().min(1, "Tanggal lahir wajib diisi"),
  jenis_kelamin: z.enum(["L", "P"], { message: "Jenis kelamin wajib dipilih" }),
  agama: z.string().min(1, "Agama wajib diisi"),
  alamat: z.string().min(1, "Alamat wajib diisi"),
  rt: z.string().min(1, "RT wajib diisi"),
  rw: z.string().min(1, "RW wajib diisi"),
  desa_kelurahan: z.string().min(1, "Desa/kelurahan wajib diisi"),
  kecamatan: z.string().min(1, "Kecamatan wajib diisi"),
  kabupaten_kota: z.string().min(1, "Kabupaten/kota wajib diisi"),
  provinsi: z.string().min(1, "Provinsi wajib diisi"),
  no_wa: z.string().min(1, "No. WA wajib diisi"),
  no_npwp: z.string().optional().default(""),
  alamat_email: z.string().email("Email tidak valid"),
  pendidikan_terakhir: z.string().min(1, "Pendidikan terakhir wajib dipilih"),
  tahun_lulus_sma: z.string().regex(/^\d{4}$/, "Tahun lulus harus 4 digit"),
  prodi_code: z.enum(PROGRAM_STUDI_CODES, { message: "Program studi wajib dipilih" }),
})

export const pengalamanSchema = z.object({
  nama_perusahaan: z.string().min(1, "Nama perusahaan wajib diisi"),
  jabatan: z.string().min(1, "Jabatan wajib diisi"),
  tahun_mulai: z.string().regex(/^\d{4}$/, "Tahun mulai harus 4 digit"),
  tahun_selesai: z
    .string()
    .regex(/^\d{4}$/, "Tahun selesai harus 4 digit")
    .or(z.literal("")),
  deskripsi: z.string().optional().default(""),
})
