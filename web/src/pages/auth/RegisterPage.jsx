import { useEffect, useState } from "react"
import { useForm } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import { useNavigate } from "react-router-dom"
import Card from "../../components/ui/Card"
import Alert from "../../components/ui/Alert"
import Button from "../../components/ui/Button"
import TextField from "../../components/forms/TextField"
import SelectField from "../../components/forms/SelectField"
import { useAuth } from "../../hooks/useAuth"
import { registerSchema } from "../../utils/validators"
import { PROGRAM_STUDI } from "../../utils/constants"
import * as authApi from "../../api/authApi"

const RegisterPage = () => {
  const navigate = useNavigate()
  const { user, setSession } = useAuth()
  const [error, setError] = useState(null)
  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm({
    resolver: zodResolver(registerSchema),
  })

  useEffect(() => {
    if (user) {
      navigate("/", { replace: true })
    }
  }, [user, navigate])

  const onSubmit = async (values) => {
    setError(null)
    try {
      const data = await authApi.register(values)
      if (data?.token && data?.user) {
        setSession(data.token, data.user)
        navigate("/me/pendaftaran")
      } else {
        navigate("/login")
      }
    } catch (err) {
      setError(err.response?.data?.message ?? "Registrasi gagal.")
    }
  }

  const prodiOptions = PROGRAM_STUDI.map((prodi) => ({
    value: prodi.kode,
    label: prodi.nama,
  }))

  return (
    <div className="max-w-md mx-auto mt-10 px-6">
      <Card title="Daftar">
        {error && (
          <div className="mb-4">
            <Alert type="error" onClose={() => setError(null)}>
              {error}
            </Alert>
          </div>
        )}
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
          <TextField
            label="Nama"
            name="name"
            register={register}
            errors={errors}
            required
          />
          <TextField
            label="Email"
            name="email"
            type="email"
            register={register}
            errors={errors}
            required
          />
          <TextField
            label="Kata Sandi"
            name="password"
            type="password"
            register={register}
            errors={errors}
            required
          />
          <SelectField
            label="Program Studi"
            name="program_studi"
            register={register}
            errors={errors}
            options={prodiOptions}
            required
          />
          <Button type="submit" loading={isSubmitting}>
            Daftar
          </Button>
        </form>
      </Card>
    </div>
  )
}

export default RegisterPage
