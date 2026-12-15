import { useCallback, useEffect, useState } from "react"
import { useForm } from "react-hook-form"
import Card from "../../components/ui/Card"
import Alert from "../../components/ui/Alert"
import Button from "../../components/ui/Button"
import LoadingSpinner from "../../components/ui/LoadingSpinner"
import FileUploadField from "../../components/forms/FileUploadField"
import { usePendaftaran } from "../../hooks/usePendaftaran"
import BackButton from "../../components/ui/BackButton"
import { downloadBerkas, listBerkas, uploadBerkas } from "../../api/berkasApi"
import { BERKAS_JENIS } from "../../utils/constants"

const JENIS_LABEL = {
  ktp: "KTP",
  kk: "Kartu Keluarga",
  ijazah_sma: "Ijazah SMA",
  tn_sma: "Transkrip Nilai SMA",
  bukti_bayar: "Bukti Pembayaran",
}

const STATUS_LABEL = {
  valid: "terverifikasi",
  menunggu: "menunggu",
  ditolak: "ditolak",
}

const BerkasSayaPage = () => {
  const { data, loading: loadingPendaftaran, error: errorPendaftaran } = usePendaftaran()
  const [berkasList, setBerkasList] = useState([])
  const [loadingBerkas, setLoadingBerkas] = useState(false)
  const [error, setError] = useState(null)
  const [busyJenis, setBusyJenis] = useState(null)
  const { register, getValues, resetField } = useForm()

  const pendaftaranId = data?.id

  const loadBerkas = useCallback(async () => {
    if (!pendaftaranId) {
      setBerkasList([])
      return
    }
    setLoadingBerkas(true)
    setError(null)
    try {
      const list = await listBerkas(pendaftaranId)
      setBerkasList(list ?? [])
    } catch (err) {
      setError(
        err.response?.data?.error ?? err.response?.data?.message ?? "Gagal memuat daftar berkas."
      )
    } finally {
      setLoadingBerkas(false)
    }
  }, [pendaftaranId])

  useEffect(() => {
    loadBerkas()
  }, [loadBerkas])

  const handleUpload = async (jenis) => {
    const files = getValues(jenis)
    const file = files?.[0]
    if (!file) {
      setError("Pilih file terlebih dahulu.")
      return
    }

    setError(null)
    setBusyJenis(jenis)
    try {
      await uploadBerkas(pendaftaranId, jenis, file)
      resetField(jenis)
      await loadBerkas()
    } catch (err) {
      setError(
        err.response?.data?.error ?? err.response?.data?.message ?? "Gagal mengunggah berkas."
      )
    } finally {
      setBusyJenis(null)
    }
  }

  const handleDownload = async (berkasId) => {
    setError(null)
    try {
      await downloadBerkas(berkasId)
    } catch (err) {
      setError(
        err.response?.data?.error ?? err.response?.data?.message ?? "Gagal mengunduh berkas."
      )
    }
  }

  if (loadingPendaftaran) {
    return <LoadingSpinner />
  }

  const byJenis = {}
  for (const berkas of berkasList) {
    byJenis[berkas.jenis] = berkas
  }

  return (
    <div className="max-w-3xl mx-auto p-6">
      <BackButton />
      <Card title="Berkas Pendaftaran">
        {errorPendaftaran && (
          <div className="mb-4">
            <Alert type="error">{errorPendaftaran}</Alert>
          </div>
        )}
        {!pendaftaranId && (
          <div className="mb-4">
            <Alert type="info">Buat formulir terlebih dahulu di halaman Formulir.</Alert>
          </div>
        )}
        {error && (
          <div className="mb-4">
            <Alert type="error" onClose={() => setError(null)}>
              {error}
            </Alert>
          </div>
        )}
        {loadingBerkas && <LoadingSpinner />}

        <div className="space-y-6">
          {BERKAS_JENIS.map((jenis) => {
            const berkas = byJenis[jenis]
            const status = berkas ? STATUS_LABEL[berkas.status] ?? berkas.status : "belum diunggah"
            return (
              <div key={jenis} className="rounded-md border border-gray-200 p-4">
                <div className="flex items-center justify-between mb-2">
                  <span className="font-medium text-gray-800">{JENIS_LABEL[jenis] ?? jenis}</span>
                  <span className="text-sm text-gray-600">{status}</span>
                </div>
                <div className="flex flex-col sm:flex-row sm:items-end gap-3">
                  <div className="flex-1">
                    <FileUploadField
                      label="Pilih file"
                      name={jenis}
                      register={register}
                      accept=".pdf,.jpg,.jpeg,.png"
                      disabled={!pendaftaranId}
                    />
                  </div>
                  <Button
                    onClick={() => handleUpload(jenis)}
                    loading={busyJenis === jenis}
                    disabled={!pendaftaranId}
                  >
                    Unggah
                  </Button>
                  {berkas && (
                    <Button variant="secondary" onClick={() => handleDownload(berkas.id)}>
                      Unduh
                    </Button>
                  )}
                </div>
              </div>
            )
          })}
        </div>
      </Card>
    </div>
  )
}

export default BerkasSayaPage
