import { useEffect, useMemo, useState } from "react"
import { useNavigate } from "react-router-dom"
import { useForm } from "react-hook-form"
import Alert from "../../components/ui/Alert"
import Badge from "../../components/ui/Badge"
import Button from "../../components/ui/Button"
import Card from "../../components/ui/Card"
import LoadingSpinner from "../../components/ui/LoadingSpinner"
import Table from "../../components/ui/Table"
import SelectField from "../../components/forms/SelectField"
import { useAuth } from "../../hooks/useAuth"
import { listPendaftaran } from "../../api/adminApi"
import { PROGRAM_STUDI, ROLE, STATUS_LABEL, STATUS_PENDAFTARAN } from "../../utils/constants"
import BackButton from "../../components/ui/BackButton"

const ADMIN_ROLES = [ROLE.ADMIN, ROLE.SUPERADMIN]

const PRODI_LABEL = Object.fromEntries(PROGRAM_STUDI.map((prodi) => [prodi.kode, prodi.nama]))

const PRODI_OPTIONS = PROGRAM_STUDI.map((prodi) => ({
  value: prodi.kode,
  label: `${prodi.kode} - ${prodi.nama}`,
}))

const STATUS_OPTIONS = Object.values(STATUS_PENDAFTARAN).map((status) => ({
  value: status,
  label: STATUS_LABEL[status] ?? status,
}))

const columns = [
  { key: "nama_lengkap", label: "Nama Lengkap" },
  { key: "program_studi", label: "Program Studi" },
  { key: "status", label: "Status", render: (row) => <Badge status={row.status} /> },
  { key: "email", label: "Email" },
]

const DaftarPendaftaranPage = () => {
  const { user } = useAuth()
  const navigate = useNavigate()
  const isAdmin = ADMIN_ROLES.includes(user?.role)
  // Dosen/ka_prodi memakai prodi milik akun; jika tidak tersedia, filter tidak dikirim.
  const fixedProdi = isAdmin ? "" : user?.program_studi ?? ""

  const [rows, setRows] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)
  const [applied, setApplied] = useState({ program_studi: "", status: "" })

  const { register, handleSubmit } = useForm({
    defaultValues: { program_studi: "", status: "" },
  })

  useEffect(() => {
    let active = true

    const load = async () => {
      setLoading(true)
      setError(null)
      try {
        const params = {}
        if (fixedProdi) params.program_studi = fixedProdi
        if (isAdmin) {
          if (applied.program_studi) params.program_studi = applied.program_studi
          if (applied.status) params.status = applied.status
        }
        const data = await listPendaftaran(params)
        if (active) setRows(data ?? [])
      } catch (err) {
        if (active) {
          setError(
            err.response?.data?.error ??
              err.response?.data?.message ??
              "Gagal memuat daftar pendaftaran."
          )
        }
      } finally {
        if (active) setLoading(false)
      }
    }

    load()
    return () => {
      active = false
    }
  }, [fixedProdi, isAdmin, applied])

  const tableData = useMemo(
    () =>
      rows.map((row) => {
        const prodiCode = row.program_studi ?? row.prodi_code ?? ""
        return {
          ...row,
          program_studi: PRODI_LABEL[prodiCode] ?? prodiCode ?? "-",
          email: row.email ?? row.alamat_email ?? "-",
        }
      }),
    [rows]
  )

  const onApplyFilter = (values) => {
    setApplied({ program_studi: values.program_studi, status: values.status })
  }

  return (
    <div className="max-w-5xl mx-auto p-6 space-y-4">
      <BackButton />
      <Card title="Daftar Pendaftaran">
        {!isAdmin && !fixedProdi && (
          <div className="mb-4">
            <Alert type="info">
              Program studi akun tidak tersedia; daftar ditampilkan tanpa filter prodi.
            </Alert>
          </div>
        )}

        {isAdmin && (
          <form
            onSubmit={handleSubmit(onApplyFilter)}
            className="mb-4 grid grid-cols-1 sm:grid-cols-3 gap-4 items-end"
          >
            <SelectField
              label="Program Studi"
              name="program_studi"
              register={register}
              options={PRODI_OPTIONS}
            />
            <SelectField
              label="Status"
              name="status"
              register={register}
              options={STATUS_OPTIONS}
            />
            <div>
              <Button type="submit">Terapkan Filter</Button>
            </div>
          </form>
        )}

        {error && (
          <div className="mb-4">
            <Alert type="error">{error}</Alert>
          </div>
        )}

        {loading ? (
          <LoadingSpinner />
        ) : (
          <div className="overflow-x-auto">
            <Table
              columns={columns}
              data={tableData}
              emptyText="Belum ada pendaftaran."
              onRowClick={(row) => navigate(`/pendaftaran/${row.id}`)}
            />
          </div>
        )}
      </Card>
    </div>
  )
}

export default DaftarPendaftaranPage
