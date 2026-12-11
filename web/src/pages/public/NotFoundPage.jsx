import { Link } from "react-router-dom"

const NotFoundPage = () => {
  return (
    <div className="max-w-md mx-auto mt-16 text-center px-6">
      <div className="text-6xl font-bold text-gray-900">404</div>
      <p className="mt-4 text-gray-600">Halaman tidak ditemukan</p>
      <Link to="/" className="mt-6 inline-block text-blue-600 hover:underline">
        Kembali ke Beranda
      </Link>
    </div>
  )
}

export default NotFoundPage
