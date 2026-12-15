import { useCallback, useEffect, useState } from "react"
import { useForm } from "react-hook-form"
import { useNavigate, useParams } from "react-router-dom"
import Alert from "../../components/ui/Alert"
import Badge from "../../components/ui/Badge"
import Button from "../../components/ui/Button"
import Card from "../../components/ui/Card"
import LoadingSpinner from "../../components/ui/LoadingSpinner"
import Table from "../../components/ui/Table"
import SelectField from "../../components/forms/SelectField"
import { getPendaftaran, updateStatus, verifyBerkas } from "../../api/adminApi"
import { downloadBerkas, listBerkas } from "../../api/berkasApi"
import { PROGRAM_STUDI, STATUS_LABEL, STATUS_PENDAFTARAN } from "../../utils/constants"
import BackButton from "../../components/ui/BackButton"

const PRODI_LABEL = Object.fromEntries(PROGRAM_STUDI.map((prodi) => [prodi.kode, prodi.nama]))

const STATUS_OPTIONS = Object.values(STATUS_PENDAFTARAN).map((status) => ({
  value: status,
  label: STATUS_LABEL[status] ?? status,
}))

const BERKAS_STATUS_LABEL = {
  menunggu: "menunggu",
  valid: "terverifikasi",
  ditolak: "ditolak",
}

const JENIS_LABEL = {
  ijazah_sma: "Ijazah SMA",
  tn_sma: "Transkrip Nilai SMA",
  ijazah_d3s1s2: "Ijazah D3/S1/S2",
  tn_d3s1s2: "Transkrip Nilai D3/S1/S2",
  ijazah_akmil: "Ijazah Akmil",
  tn_ijazah_akmil: "Transkrip Nilai Akmil",
  ktp: "KTP",
  kk: "Kartu Keluarga",
  sk: "Surat Keterangan",
  akte_lahir: "Akte Lahir",
  npwp: "NPWP",
  pendukung: "Berkas Pendukung",
  bukti_bayar: "Bukti Pembayaran",
}

const FIELDS = [
  ["nama_lengkap", "Nama Lengkap"],
  ["nama_ibu_kandung", "Nama Ibu Kandung"],
  ["tempat_lahir", "Tempat Lahir"],
  ["tanggal_lahir", "Tanggal Lahir"],
  ["jenis_kelamin", "Jenis Kelamin"],
  ["agama", "Agama"],
  ["nik_noktp", "NIK / No. KTP"],
  ["alamat", "Alamat"],
  ["rt", "RT"],
  ["rw", "RW"],
  ["desa_kelurahan", "Desa / Kelurahan"],
  ["kecamatan", "Kecamatan"],
  ["kabupaten_kota", "Kabupaten / Kota"],
  ["provinsi", "Provinsi"],
  ["no_wa", "No. WA"],
  ["no_npwp", "No. NPWP"],
  ["alamat_email", "Email"],
  ["pendidikan_terakhir", "Pendidikan Terakhir"],
  ["tahun_lulus_sma", "Tahun Lulus SMA"],
]

const formatValue = (key, value) => {
  if (value === null || value === undefined || value === "") return "-"
  if (key === "tanggal_lahir") return String(value).slice(0, 10)
  if (key === "jenis_kelamin") return value === "L" ? "Laki-laki" : value === "P" ? "Perempuan" : value
  if (key === "prodi_code") return PRODI_LABEL[value] ? `${value} - ${PRODI_LABEL[value]}` : value
  return String(value)
}

const errorMessage = (err, fallback) =>
  err.response?.data?.error ?? err.response?.data?.message ?? fallback

const DetailPendaftaranPage = () => {
  const { id } = useParams()
  const navigate = useNavigate()

  const [detail, setDetail] = useState(null)
  const [berkasList, setBerkasList] = useState([])
  const [loading, setLoading] = useState(true)
  const [loadingBerkas, setLoadingBerkas] = useState(false)
  const [error, setError] = useState(null)
  const [berkasError, setBerkasError] = useState(null)
  const [success, setSuccess] = useState(null)
  const [actionError, setActionError] = useState(null)
  const [verifyingId, setVerifyingId] = useState(null)

  const {
    register,
    handleSubmit,
    reset,
    formState: { isSubmitting },
  } = useForm({ defaultValues: { status: "" } })

  const loadDetail = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const data = await getPendaftaran(id)
      setDetail(data)
    } catch (err) {
      setError(errorMessage(err, "Gagal memuat detail pendaftaran."))
    } finally {
      setLoading(false)
    }
  }, [id])

  const loadBerkas = useCallback(async () => {
    setLoadingBerkas(true)
    setBerkasError(null)
    try {
      const list = await listBerkas(id)
      setBerkasList(list ?? [])
    } catch (err) {
      setBerkasError(errorMessage(err, "Gagal memuat daftar berkas."))
    } finally {
      setLoadingBerkas(false)
    }
  }, [id])

  useEffect(() => {
    loadDetail()
    loadBerkas()
  }, [loadDetail, loadBerkas])

  useEffect(() => {
    if (detail?.status) reset({ status: detail.status })
  }, [detail?.status, reset])

  const onSubmitStatus = async (values) => {
    setSuccess(null)
    setActionError(null)
    try {
      await updateStatus(id, values.status)
      setSuccess("Status pendaftaran diperbarui.")
      await loadDetail()
    } catch (err) {
      setActionError(errorMessage(err, "Gagal mengubah status pendaftaran."))
    }
  }

  const handleVerify = async (berkasId) => {
    setSuccess(null)
    setActionError(null)
    setVerifyingId(berkasId)
    try {
      await verifyBerkas(berkasId)
      setSuccess("Berkas diverifikasi.")
      await Promise.all([loadDetail(), loadBerkas()])
    } catch (err) {
      setActionError(errorMessage(err, "Gagal memverifikasi berkas."))
    } finally {
      setVerifyingId(null)
    }
  }

  const handleDownload = async (berkasId) => {
    setActionError(null)
    try {
      await downloadBerkas(berkasId)
    } catch (err) {
      setActionError(errorMessage(err, "Gagal mengunduh berkas."))
    }
  }

  if (loading && !detail) {
    return <LoadingSpinner />
  }

  if (error && !detail) {
    return (
      <div className="max-w-4xl mx-auto p-6">
        <Alert type="error">{error}</Alert>
      </div>
    )
  }

  const berkasColumns = [
    {
      key: "jenis",
      label: "Jenis",
      render: (row) => JENIS_LABEL[row.jenis] ?? row.jenis,
    },
    { key: "nama_asli", label: "Nama File" },
    {
      key: "status",
      label: "Status",
      render: (row) => BERKAS_STATUS_LABEL[row.status] ?? row.status,
    },
    {
      key: "aksi",
      label: "Aksi",
      render: (row) => (
        <div className="flex gap-2">
          <Button variant="secondary" onClick={() => handleDownload(row.id)}>
            Unduh
          </Button>
          {row.status !== "valid" && (
            <Button
              onClick={() => handleVerify(row.id)}
              loading={verifyingId === row.id}
            >
              Verifikasi
            </Button>
          )}
        </div>
      ),
    },
  ]

  return (
    <div className="max-w-4xl mx-auto p-6 space-y-6">
      <BackButton />
      {success && (
        <Alert type="success" onClose={() => setSuccess(null)}>
          {success}
        </Alert>
      )}
      {actionError && (
        <Alert type="error" onClose={() => setActionError(null)}>
          {actionError}
        </Alert>
      )}
      {error && (
        <Alert type="error" onClose={() => setError(null)}>
          {error}
        </Alert>
      )}

      <Card title="Data Pendaftaran">
        <div className="mb-4 flex items-center gap-2">
          <span className="text-sm text-gray-600">Status:</span>
          <Badge status={detail.status} />
        </div>
        <dl className="grid grid-cols-1 sm:grid-cols-2 gap-x-6 gap-y-3">
          <div>
            <dt className="text-xs text-gray-500">Program Studi</dt>
            <dd className="text-sm text-gray-800">
              {formatValue("prodi_code", detail.prodi_code)}
            </dd>
          </div>
          {FIELDS.map(([key, label]) => (
            <div key={key}>
              <dt className="text-xs text-gray-500">{label}</dt>
              <dd className="text-sm text-gray-800 break-words">
                {formatValue(key, detail[key])}
              </dd>
            </div>
          ))}
          {detail.catatan_status && (
            <div className="sm:col-span-2">
              <dt className="text-xs text-gray-500">Catatan Status</dt>
              <dd className="text-sm text-gray-800 break-words">{detail.catatan_status}</dd>
            </div>
          )}
        </dl>
      </Card>

      <Card title="Berkas">
        {berkasError && (
          <div className="mb-4">
            <Alert type="error">{berkasError}</Alert>
          </div>
        )}
        {loadingBerkas ? (
          <LoadingSpinner />
        ) : (
          <div className="overflow-x-auto">
            <Table columns={berkasColumns} data={berkasList} emptyText="Belum ada berkas." />
          </div>
        )}
      </Card>

      <Card title="Ubah Status">
        <form
          onSubmit={handleSubmit(onSubmitStatus)}
          className="flex flex-col sm:flex-row sm:items-end gap-3"
        >
          <div className="flex-1">
            <SelectField
              label="Status"
              name="status"
              register={register}
              options={STATUS_OPTIONS}
            />
          </div>
          <div>
            <Button type="submit" loading={isSubmitting}>
              Ubah Status
            </Button>
          </div>
        </form>
      </Card>

      <Card title="Asesmen">
        <Button onClick={() => navigate(`/pendaftaran/${id}/asesmen`)}>
          Input Nilai Asesmen
        </Button>
      </Card>
    </div>
  )
}

export default DetailPendaftaranPage
