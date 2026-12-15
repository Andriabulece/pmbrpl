import { useMemo, useState } from "react"
import Card from "../../components/ui/Card"
import Alert from "../../components/ui/Alert"
import Badge from "../../components/ui/Badge"
import Button from "../../components/ui/Button"
import LoadingSpinner from "../../components/ui/LoadingSpinner"
import PendaftaranForm from "../../components/forms/PendaftaranForm"
import { usePendaftaran } from "../../hooks/usePendaftaran"
import BackButton from "../../components/ui/BackButton"
import {
  saveMyPendaftaran,
  submitMyPendaftaran,
} from "../../api/pendaftaranApi"
import { STATUS_PENDAFTARAN } from "../../utils/constants"

const FormulirPage = () => {
  const { data, loading, error, refetch } = usePendaftaran()
  const [success, setSuccess] = useState(null)
  const [actionError, setActionError] = useState(null)
  const [submitting, setSubmitting] = useState(false)

  const initialValues = useMemo(() => {
    if (!data) return {}
    return {
      nama_lengkap: data.nama_lengkap ?? "",
      nama_ibu_kandung: data.nama_ibu_kandung ?? "",
      nik_noktp: data.nik_noktp ?? "",
      tempat_lahir: data.tempat_lahir ?? "",
      tanggal_lahir: data.tanggal_lahir ? String(data.tanggal_lahir).slice(0, 10) : "",
      jenis_kelamin: data.jenis_kelamin ?? "",
      agama: data.agama ?? "",
      alamat: data.alamat ?? "",
      rt: data.rt ?? "",
      rw: data.rw ?? "",
      desa_kelurahan: data.desa_kelurahan ?? "",
      kecamatan: data.kecamatan ?? "",
      kabupaten_kota: data.kabupaten_kota ?? "",
      provinsi: data.provinsi ?? "",
      no_wa: data.no_wa ?? "",
      no_npwp: data.no_npwp ?? "",
      alamat_email: data.alamat_email ?? "",
      pendidikan_terakhir: data.pendidikan_terakhir ?? "",
      tahun_lulus_sma: data.tahun_lulus_sma ? String(data.tahun_lulus_sma) : "",
      prodi_code: data.prodi_code ?? "",
    }
  }, [data])

  if (loading) {
    return <LoadingSpinner />
  }

  if (error) {
    return (
      <div className="max-w-3xl mx-auto p-6">
        <Alert type="error">{error}</Alert>
      </div>
    )
  }

  const status = data?.status
  const disabled =
    !!status && status !== STATUS_PENDAFTARAN.DRAFT && status !== STATUS_PENDAFTARAN.DITOLAK

  const handleSave = async (values) => {
    setSuccess(null)
    setActionError(null)
    try {
      await saveMyPendaftaran({
        ...values,
        no_npwp: values.no_npwp ?? "",
        tahun_lulus_sma: Number(values.tahun_lulus_sma),
      })
      setSuccess("Formulir tersimpan.")
      await refetch()
    } catch (err) {
      setActionError(
        err.response?.data?.error ?? err.response?.data?.message ?? "Gagal menyimpan formulir."
      )
    }
  }

  const handleSubmit = async () => {
    if (!window.confirm("Ajukan pendaftaran? Formulir tidak dapat diubah setelah diajukan.")) {
      return
    }
    setSuccess(null)
    setActionError(null)
    setSubmitting(true)
    try {
      await submitMyPendaftaran()
      setSuccess("Pendaftaran diajukan.")
      await refetch()
    } catch (err) {
      setActionError(
        err.response?.data?.error ?? err.response?.data?.message ?? "Gagal mengajukan pendaftaran."
      )
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="max-w-3xl mx-auto p-6 space-y-4">
      <BackButton />
      <Card title="Formulir Pendaftaran">
        {status && (
          <div className="mb-4 flex items-center gap-2">
            <span className="text-sm text-gray-600">Status:</span>
            <Badge status={status} />
          </div>
        )}

        {success && (
          <div className="mb-4">
            <Alert type="success" onClose={() => setSuccess(null)}>
              {success}
            </Alert>
          </div>
        )}
        {actionError && (
          <div className="mb-4">
            <Alert type="error" onClose={() => setActionError(null)}>
              {actionError}
            </Alert>
          </div>
        )}
        {disabled && (
          <div className="mb-4">
            <Alert type="info">Formulir tidak dapat diubah pada status saat ini.</Alert>
          </div>
        )}

        <PendaftaranForm initialValues={initialValues} onSubmit={handleSave} disabled={disabled} />

        {status === STATUS_PENDAFTARAN.DRAFT && (
          <div className="mt-4">
            <Button onClick={handleSubmit} loading={submitting}>
              Ajukan Pendaftaran
            </Button>
          </div>
        )}
      </Card>
    </div>
  )
}

export default FormulirPage
