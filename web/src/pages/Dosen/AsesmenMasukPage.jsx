import { useState } from "react"
import { useForm } from "react-hook-form"
import { useNavigate, useParams } from "react-router-dom"
import Alert from "../../components/ui/Alert"
import Button from "../../components/ui/Button"
import Card from "../../components/ui/Card"
import TextField from "../../components/forms/TextField"
import BackButton from "../../components/ui/BackButton"
import { submitAsesmen } from "../../api/adminApi"

const FIELD_CLASS =
  "mt-1 block w-full rounded-md border border-gray-300 px-3 py-2 shadow-sm focus:border-blue-500 focus:ring-blue-500"

const AsesmenMasukPage = () => {
  const { id } = useParams()
  const navigate = useNavigate()
  const [success, setSuccess] = useState(null)
  const [error, setError] = useState(null)

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm({
    defaultValues: { nama_assesmen: "", nilai: "", catatan: "" },
  })

  const onSubmit = async (values) => {
    setSuccess(null)
    setError(null)
    const payload = {
      nama_assesmen: values.nama_assesmen.trim(),
      nilai: Number(values.nilai),
      catatan: values.catatan ?? "",
    }
    try {
      await submitAsesmen(id, payload)
      setSuccess("Asesmen tersimpan.")
      reset({ nama_assesmen: "", nilai: "", catatan: "" })
    } catch (err) {
      setError(
        err.response?.data?.error ?? err.response?.data?.message ?? "Gagal menyimpan asesmen."
      )
    }
  }

  return (
    <div className="max-w-3xl mx-auto p-6 space-y-4">
      <BackButton />
      <Card title="Input Nilai Asesmen">
        {success && (
          <div className="mb-4">
            <Alert type="success" onClose={() => setSuccess(null)}>
              {success}
            </Alert>
          </div>
        )}
        {error && (
          <div className="mb-4">
            <Alert type="error" onClose={() => setError(null)}>
              {error}
            </Alert>
          </div>
        )}

        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
          <TextField
            label="Nama Asesmen"
            name="nama_assesmen"
            register={(name) => register(name, { required: "Nama asesmen wajib diisi" })}
            errors={errors}
            required
          />
          <TextField
            label="Nilai"
            name="nilai"
            type="number"
            min="0"
            max="100"
            step="0.01"
            register={(name) =>
              register(name, {
                required: "Nilai wajib diisi",
                valueAsNumber: true,
                min: { value: 0, message: "Nilai minimal 0" },
                max: { value: 100, message: "Nilai maksimal 100" },
              })
            }
            errors={errors}
            required
          />
          <div>
            <label htmlFor="catatan" className="block text-sm font-medium text-gray-700">
              Catatan
            </label>
            <textarea
              id="catatan"
              rows={4}
              className={FIELD_CLASS}
              {...register("catatan")}
            />
          </div>

          <div className="flex gap-3">
            <Button type="submit" loading={isSubmitting}>
              Simpan Asesmen
            </Button>
            <Button
              type="button"
              variant="secondary"
              onClick={() => navigate(`/pendaftaran/${id}`)}
            >
              Kembali ke Detail
            </Button>
          </div>
        </form>
      </Card>
    </div>
  )
}

export default AsesmenMasukPage
