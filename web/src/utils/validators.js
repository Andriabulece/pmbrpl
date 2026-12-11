import { z } from "zod"
import { PROGRAM_STUDI } from "./constants"

const PROGRAM_STUDI_CODES = PROGRAM_STUDI.map((prodi) => prodi.kode)

export const loginSchema = z.object({
  email: z.string().email("Email tidak valid"),
  password: z.string().min(1, "Kata sandi wajib diisi"),
})

export const registerSchema = z.object({
  name: z.string().min(1, "Nama wajib diisi"),
  email: z.string().email("Email tidak valid"),
  password: z.string().min(8, "Kata sandi minimal 8 karakter"),
  program_studi: z.enum(PROGRAM_STUDI_CODES, { message: "Program studi wajib dipilih" }),
})

export const pendaftaranSchema = z.object({
  nama_lengkap: z.string().min(1, "Nama lengkap wajib diisi"),
  nik_noktp: z.string().regex(/^\d{16}$/, "NIK harus 16 digit angka"),
  tempat_lahir: z.string().min(1, "Tempat lahir wajib diisi"),
  tanggal_lahir: z.string().min(1, "Tanggal lahir wajib diisi"),
  alamat: z.string().min(1, "Alamat wajib diisi"),
  no_wa: z.string().min(1, "No. WA wajib diisi"),
  alamat_email: z.string().email("Email tidak valid"),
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
