import { Link } from "react-router-dom"
import Card from "../../components/ui/Card"
import Badge from "../../components/ui/Badge"
import LoadingSpinner from "../../components/ui/LoadingSpinner"
import Alert from "../../components/ui/Alert"
import { useAuth } from "../../hooks/useAuth"
import { usePendaftaran } from "../../hooks/usePendaftaran"
import BackButton from "../../components/ui/BackButton"

const MENU = [
  { to: "/me/pendaftaran", label: "Formulir Pendaftaran" },
  { to: "/me/pengalaman", label: "Pengalaman Kerja" },
  { to: "/me/berkas", label: "Berkas" },
  { to: "/me/asesmen", label: "Hasil Asesmen" },
]

const BerandaMahasiswa = () => {
  const { user } = useAuth()
  const { data, loading, error } = usePendaftaran()

  return (
    <div className="max-w-3xl mx-auto p-6 space-y-6">
      <BackButton />
      <Card title="Beranda Mahasiswa">
        <p className="text-gray-700">
          Selamat datang, <span className="font-medium">{user?.name || user?.username}</span>
        </p>
        <div className="mt-3 flex items-center gap-2 text-sm text-gray-600">
          Status pendaftaran:
          {loading ? (
            <LoadingSpinner text="Memuat..." />
          ) : data ? (
            <Badge status={data.status} />
          ) : (
            <span>Belum ada pendaftaran</span>
          )}
        </div>
        {error && (
          <div className="mt-3">
            <Alert type="error">{error}</Alert>
          </div>
        )}
      </Card>

      <Card title="Menu">
        <div className="grid gap-3 sm:grid-cols-2">
          {MENU.map((item) => (
            <Link
              key={item.to}
              to={item.to}
              className="block rounded-md border border-gray-200 px-4 py-3 text-gray-700 hover:border-blue-400 hover:text-blue-600 transition"
            >
              {item.label}
            </Link>
          ))}
        </div>
      </Card>
    </div>
  )
}

export default BerandaMahasiswa
