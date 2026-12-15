import { useCallback, useEffect, useState } from "react"
import { useForm } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import Card from "../../components/ui/Card"
import Alert from "../../components/ui/Alert"
import Button from "../../components/ui/Button"
import LoadingSpinner from "../../components/ui/LoadingSpinner"
import TextField from "../../components/forms/TextField"
import BackButton from "../../components/ui/BackButton"
import {
  addPengalaman,
  deletePengalaman,
  listPengalaman,
} from "../../api/pendaftaranApi"
import { pengalamanSchema } from "../../utils/validators"

const emptyValues = {
  nama_perusahaan: "",
  jabatan: "",
  tahun_mulai: "",
  tahun_selesai: "",
  deskripsi: "",
}

const PengalamanKerjaPage = () => {
  const [items, setItems] = useState([])
  const [loading, setLoading] = useState(true)
  const [listError, setListError] = useState(null)
  const [formError, setFormError] = useState(null)
  const [deletingId, setDeletingId] = useState(null)
  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm({
    resolver: zodResolver(pengalamanSchema),
    defaultValues: emptyValues,
  })

  const loadItems = useCallback(async () => {
    setLoading(true)
    setListError(null)
    try {
      const data = await listPengalaman()
      setItems(data ?? [])
    } catch (err) {
      setListError(
        err.response?.data?.error ?? err.response?.data?.message ?? "Gagal memuat pengalaman kerja."
      )
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    loadItems()
  }, [loadItems])

  const onSubmit = async (values) => {
    setFormError(null)
    try {
      await addPengalaman(values)
      reset(emptyValues)
      await loadItems()
    } catch (err) {
      setFormError(
        err.response?.data?.error ?? err.response?.data?.message ?? "Gagal menyimpan pengalaman kerja."
      )
    }
  }

  const handleDelete = async (id) => {
    if (!window.confirm("Hapus pengalaman kerja ini?")) return
    setListError(null)
    setDeletingId(id)
    try {
      await deletePengalaman(id)
      await loadItems()
    } catch (err) {
      setListError(
        err.response?.data?.error ?? err.response?.data?.message ?? "Gagal menghapus pengalaman kerja."
      )
    } finally {
      setDeletingId(null)
    }
  }

  return (
    <div className="max-w-4xl mx-auto p-6 space-y-6">
      <BackButton />
      <Card title="Tambah Pengalaman Kerja">
        {formError && (
          <div className="mb-4">
            <Alert type="error" onClose={() => setFormError(null)}>
              {formError}
            </Alert>
          </div>
        )}
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <TextField
              label="Nama Perusahaan"
              name="nama_perusahaan"
              register={register}
              errors={errors}
              required
            />
            <TextField
              label="Jabatan"
              name="jabatan"
              register={register}
              errors={errors}
              required
            />
            <TextField
              label="Tahun Mulai"
              name="tahun_mulai"
              register={register}
              errors={errors}
              required
              placeholder="Contoh: 2020"
            />
            <TextField
              label="Tahun Selesai"
              name="tahun_selesai"
              register={register}
              errors={errors}
              placeholder="Kosongkan jika masih bekerja"
            />
            <div className="sm:col-span-2">
              <TextField
                label="Deskripsi"
                name="deskripsi"
                register={register}
                errors={errors}
              />
            </div>
          </div>
          <Button type="submit" loading={isSubmitting}>
            Tambah
          </Button>
        </form>
      </Card>

      <Card title="Daftar Pengalaman Kerja">
        {listError && (
          <div className="mb-4">
            <Alert type="error" onClose={() => setListError(null)}>
              {listError}
            </Alert>
          </div>
        )}
        {loading ? (
          <LoadingSpinner />
        ) : (
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-gray-200">
              <thead>
                <tr>
                  {["Nama Perusahaan", "Jabatan", "Tahun Mulai", "Tahun Selesai", "Aksi"].map(
                    (label) => (
                      <th
                        key={label}
                        className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider"
                      >
                        {label}
                      </th>
                    )
                  )}
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-200">
                {items.length === 0 ? (
                  <tr>
                    <td colSpan={5} className="px-4 py-3 text-sm text-gray-500">
                      Tidak ada data
                    </td>
                  </tr>
                ) : (
                  items.map((item) => (
                    <tr key={item.id}>
                      <td className="px-4 py-3 text-sm text-gray-700">{item.nama_perusahaan}</td>
                      <td className="px-4 py-3 text-sm text-gray-700">{item.posisi}</td>
                      <td className="px-4 py-3 text-sm text-gray-700">{item.tahun_mulai}</td>
                      <td className="px-4 py-3 text-sm text-gray-700">{item.tahun_selesai || "-"}</td>
                      <td className="px-4 py-3 text-sm">
                        <Button
                          variant="danger"
                          onClick={() => handleDelete(item.id)}
                          loading={deletingId === item.id}
                        >
                          Hapus
                        </Button>
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        )}
      </Card>
    </div>
  )
}

export default PengalamanKerjaPage
