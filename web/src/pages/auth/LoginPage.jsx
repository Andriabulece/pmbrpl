import { useEffect, useState } from "react"
import { useForm } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import { useNavigate } from "react-router-dom"
import Card from "../../components/ui/Card"
import Alert from "../../components/ui/Alert"
import Button from "../../components/ui/Button"
import TextField from "../../components/forms/TextField"
import { useAuth } from "../../hooks/useAuth"
import { loginSchema } from "../../utils/validators"
import * as authApi from "../../api/authApi"

const LoginPage = () => {
  const navigate = useNavigate()
  const { user, setSession } = useAuth()
  const [error, setError] = useState(null)
  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm({
    resolver: zodResolver(loginSchema),
  })

  useEffect(() => {
    if (user) {
      navigate("/", { replace: true })
    }
  }, [user, navigate])

  const onSubmit = async (values) => {
    setError(null)
    try {
      const { token, user: loggedInUser } = await authApi.login(values.username, values.password)
      setSession(token, loggedInUser)
      navigate("/")
    } catch (err) {
      setError(
        err.response?.data?.message ??
          err.response?.data?.error ??
          "Login gagal. Periksa username dan kata sandi."
      )
    }
  }

  return (
    <div className="max-w-md mx-auto mt-10 px-6">
      <Card title="Masuk">
        {error && (
          <div className="mb-4">
            <Alert type="error" onClose={() => setError(null)}>
              {error}
            </Alert>
          </div>
        )}
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
          <TextField
            label="Username"
            name="username"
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
          <Button type="submit" loading={isSubmitting}>
            Masuk
          </Button>
        </form>
      </Card>
    </div>
  )
}

export default LoginPage
