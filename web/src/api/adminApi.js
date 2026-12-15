import api from "./client"

// Backend membaca query "prodi" (kode prodi), bukan "program_studi".
export const listPendaftaran = async (params = {}) => {
  const query = {}
  if (params.program_studi) query.prodi = params.program_studi
  if (params.status) query.status = params.status

  const { data } = await api.get("/pendaftaran", { params: query })
  return data.data
}

export const getPendaftaran = async (id) => {
  const { data } = await api.get(`/pendaftaran/${id}`)
  return data.data
}

export const updateStatus = async (id, status) => {
  const { data } = await api.patch(`/pendaftaran/${id}/status`, { status })
  return data.data
}

// Ejaan URL mengikuti backend: "assesmen" (bukan "asesmen"). Backend juga
// mewajibkan nama_assesmen, jadi payload halaman menyertakannya.
export const submitAsesmen = async (id, payload) => {
  const { data } = await api.post(`/pendaftaran/${id}/assesmen`, payload)
  return data.data
}

// Backend mewajibkan body { status } dan hanya menerima "valid"/"ditolak".
export const verifyBerkas = async (berkasId) => {
  const { data } = await api.patch(`/berkas/${berkasId}/verify`, { status: "valid" })
  return data
}

// Backend belum menyediakan GET /users. Halaman menampilkan error dari backend
// apa adanya; endpoint tidak dikarang.
export const listUsers = async () => {
  const { data } = await api.get("/users")
  return data.data
}
