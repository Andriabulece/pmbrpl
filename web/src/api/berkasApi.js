import api from "./client"

export const listBerkas = async (pendaftaranId) => {
  const { data } = await api.get(`/pendaftaran/${pendaftaranId}/berkas`)
  return data.data
}

export const uploadBerkas = async (pendaftaranId, jenis, file) => {
  const formData = new FormData()
  formData.append("jenis", jenis)
  // Backend membaca field multipart bernama "berkas" (c.FormFile("berkas")).
  formData.append("berkas", file)

  const { data } = await api.post(`/pendaftaran/${pendaftaranId}/berkas`, formData)
  return data.data
}

export const downloadBerkas = async (berkasId) => {
  const { data } = await api.get(`/berkas/${berkasId}/download`, {
    responseType: "blob",
  })

  const url = URL.createObjectURL(data)
  const anchor = document.createElement("a")
  anchor.href = url
  anchor.click()
  URL.revokeObjectURL(url)
}
