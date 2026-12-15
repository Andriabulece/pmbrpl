import api from "./client"

export const getMyPendaftaran = async () => {
  const { data } = await api.get("/me/pendaftaran")
  return data.data
}

export const saveMyPendaftaran = async (payload) => {
  const { data } = await api.post("/me/pendaftaran", payload)
  return data.data
}

export const submitMyPendaftaran = async () => {
  const { data } = await api.post("/me/pendaftaran/submit")
  return data.data
}

// Backend tidak menyediakan GET /me/pengalaman. Endpoint yang tersedia adalah
// GET /pendaftaran/:id/pengalaman, jadi id pendaftaran milik user diambil dulu.
export const listPengalaman = async () => {
  let pendaftaran
  try {
    const { data } = await api.get("/me/pendaftaran")
    pendaftaran = data.data
  } catch (err) {
    if (err.response?.status === 404) return []
    throw err
  }
  if (!pendaftaran?.id) return []

  const { data } = await api.get(`/pendaftaran/${pendaftaran.id}/pengalaman`)
  return data.data
}

export const addPengalaman = async (payload) => {
  const { data } = await api.post("/me/pengalaman", {
    nama_perusahaan: payload.nama_perusahaan,
    posisi: payload.jabatan,
    tahun_mulai: Number(payload.tahun_mulai) || 0,
    tahun_selesai: Number(payload.tahun_selesai) || 0,
    keterangan: payload.deskripsi ?? "",
  })
  return data.data
}

export const deletePengalaman = async (id) => {
  const { data } = await api.delete(`/me/pengalaman/${id}`)
  return data
}

// Backend tidak menyediakan GET /me/asesmen. Endpoint yang tersedia adalah
// GET /pendaftaran/:id/assesmen, jadi id pendaftaran milik user diambil dulu.
export const getMyAsesmen = async () => {
  let pendaftaran
  try {
    const { data } = await api.get("/me/pendaftaran")
    pendaftaran = data.data
  } catch (err) {
    if (err.response?.status === 404) return []
    throw err
  }
  if (!pendaftaran?.id) return []

  const { data } = await api.get(`/pendaftaran/${pendaftaran.id}/assesmen`)
  return data.data
}
