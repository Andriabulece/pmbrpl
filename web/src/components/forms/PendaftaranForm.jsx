import { useEffect } from "react"
import { useForm } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import TextField from "./TextField"
import SelectField from "./SelectField"
import Button from "../ui/Button"
import { pendaftaranSchema } from "../../utils/validators"
import { PROGRAM_STUDI } from "../../utils/constants"

const EMPTY_VALUES = {}

const PendaftaranForm = ({
  initialValues = EMPTY_VALUES,
  onSubmit,
  submitLabel = "Simpan",
  disabled = false,
}) => {
  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm({
    resolver: zodResolver(pendaftaranSchema),
    defaultValues: initialValues,
  })

  useEffect(() => {
    reset(initialValues)
  }, [initialValues, reset])

  const prodiOptions = PROGRAM_STUDI.map((prodi) => ({
    value: prodi.kode,
    label: prodi.nama,
  }))

  const genderOptions = [
    { value: "L", label: "Laki-laki" },
    { value: "P", label: "Perempuan" },
  ]

  const pendidikanOptions = ["SMA/SMK", "D3", "S1", "S2", "S3"].map((value) => ({
    value,
    label: value,
  }))

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
      <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <TextField
          label="Nama Lengkap"
          name="nama_lengkap"
          register={register}
          errors={errors}
          required
          disabled={disabled}
        />
        <TextField
          label="Nama Ibu Kandung"
          name="nama_ibu_kandung"
          register={register}
          errors={errors}
          required
          disabled={disabled}
        />
        <TextField
          label="NIK"
          name="nik_noktp"
          register={register}
          errors={errors}
          required
          placeholder="16 digit angka"
          disabled={disabled}
        />
        <TextField
          label="Tempat Lahir"
          name="tempat_lahir"
          register={register}
          errors={errors}
          required
          disabled={disabled}
        />
        <TextField
          label="Tanggal Lahir"
          name="tanggal_lahir"
          type="date"
          register={register}
          errors={errors}
          required
          disabled={disabled}
        />
        <SelectField
          label="Jenis Kelamin"
          name="jenis_kelamin"
          register={register}
          errors={errors}
          options={genderOptions}
          required
          disabled={disabled}
        />
        <TextField
          label="Agama"
          name="agama"
          register={register}
          errors={errors}
          required
          disabled={disabled}
        />
        <TextField
          label="No. WA"
          name="no_wa"
          register={register}
          errors={errors}
          required
          disabled={disabled}
        />
        <TextField
          label="Email"
          name="alamat_email"
          type="email"
          register={register}
          errors={errors}
          required
          disabled={disabled}
        />
        <TextField
          label="No. NPWP"
          name="no_npwp"
          register={register}
          errors={errors}
          disabled={disabled}
        />
        <div className="sm:col-span-2">
          <TextField
            label="Alamat"
            name="alamat"
            register={register}
            errors={errors}
            required
            disabled={disabled}
          />
        </div>
        <TextField
          label="RT"
          name="rt"
          register={register}
          errors={errors}
          required
          disabled={disabled}
        />
        <TextField
          label="RW"
          name="rw"
          register={register}
          errors={errors}
          required
          disabled={disabled}
        />
        <TextField
          label="Desa / Kelurahan"
          name="desa_kelurahan"
          register={register}
          errors={errors}
          required
          disabled={disabled}
        />
        <TextField
          label="Kecamatan"
          name="kecamatan"
          register={register}
          errors={errors}
          required
          disabled={disabled}
        />
        <TextField
          label="Kabupaten / Kota"
          name="kabupaten_kota"
          register={register}
          errors={errors}
          required
          disabled={disabled}
        />
        <TextField
          label="Provinsi"
          name="provinsi"
          register={register}
          errors={errors}
          required
          disabled={disabled}
        />
        <SelectField
          label="Pendidikan Terakhir"
          name="pendidikan_terakhir"
          register={register}
          errors={errors}
          options={pendidikanOptions}
          required
          disabled={disabled}
        />
        <TextField
          label="Tahun Lulus SMA"
          name="tahun_lulus_sma"
          type="number"
          register={register}
          errors={errors}
          required
          disabled={disabled}
        />
        <SelectField
          label="Program Studi"
          name="prodi_code"
          register={register}
          errors={errors}
          options={prodiOptions}
          required
          disabled={disabled}
        />
      </div>
      {!disabled && (
        <Button type="submit" loading={isSubmitting}>
          {submitLabel}
        </Button>
      )}
    </form>
  )
}

export default PendaftaranForm
