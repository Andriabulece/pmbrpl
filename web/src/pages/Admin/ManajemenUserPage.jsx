import { useEffect, useState } from "react"
import Alert from "../../components/ui/Alert"
import Card from "../../components/ui/Card"
import LoadingSpinner from "../../components/ui/LoadingSpinner"
import Table from "../../components/ui/Table"
import BackButton from "../../components/ui/BackButton"
import { listUsers } from "../../api/adminApi"

const columns = [
  { key: "nama_lengkap", label: "Nama" },
  { key: "email", label: "Email" },
  { key: "role", label: "Peran" },
  { key: "prodi_code", label: "Prodi" },
  { key: "is_active", label: "Aktif", render: (row) => (row.is_active ? "Ya" : "Tidak") },
]

const ManajemenUserPage = () => {
  const [users, setUsers] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)

  useEffect(() => {
    let active = true

    listUsers()
      .then((data) => {
        if (active) setUsers(data ?? [])
      })
      .catch((err) => {
        if (active) {
          setError(
            err.response?.data?.error ??
              err.response?.data?.message ??
              "Gagal memuat daftar pengguna."
          )
        }
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [])

  return (
    <div className="max-w-5xl mx-auto p-6 space-y-4">
      <BackButton />
      <Card title="Manajemen Pengguna">
        <p className="mb-4 text-sm text-gray-500">
          Halaman ini hanya menampilkan daftar pengguna (read-only).
        </p>
        {error && (
          <div className="mb-4">
            <Alert type="error">{error}</Alert>
          </div>
        )}
        {loading ? (
          <LoadingSpinner />
        ) : (
          !error && (
            <div className="overflow-x-auto">
              <Table columns={columns} data={users} emptyText="Belum ada pengguna." />
            </div>
          )
        )}
      </Card>
    </div>
  )
}

export default ManajemenUserPage
