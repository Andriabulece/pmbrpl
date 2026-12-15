import { Route, Routes } from "react-router-dom"
import ProtectedRoute from "../components/common/ProtectedRoute"
import ProgramStudiList from "../pages/public/ProgramStudiList"
import NotFoundPage from "../pages/public/NotFoundPage"
import LoginPage from "../pages/auth/LoginPage"
import RegisterPage from "../pages/auth/RegisterPage"
import KomponenDemo from "../pages/public/KomponenDemo"
import FormDemo from "../pages/public/FormDemo"
import BerandaMahasiswa from "../pages/Mahasiswa/BerandaMahasiswa"
import FormulirPage from "../pages/Mahasiswa/FormulirPage"
import PengalamanKerjaPage from "../pages/Mahasiswa/PengalamanKerjaPage"
import AsesmenSayaPage from "../pages/Mahasiswa/AsesmenSayaPage"
import BerkasSayaPage from "../pages/Mahasiswa/BerkasSayaPage"
import DaftarPendaftaranPage from "../pages/Dosen/DaftarPendaftaranPage"
import DetailPendaftaranPage from "../pages/Dosen/DetailPendaftaranPage"
import AsesmenMasukPage from "../pages/Dosen/AsesmenMasukPage"
import ManajemenUserPage from "../pages/Admin/ManajemenUserPage"

const AppRoutes = () => {
  return (
    <Routes>
      <Route path="/" element={<ProgramStudiList />} />
      <Route path="/login" element={<LoginPage />} />
      <Route path="/register" element={<RegisterPage />} />
      <Route path="/program-studi" element={<ProgramStudiList />} />
      <Route path="/komponen-demo" element={<KomponenDemo />} />
      <Route path="/form-demo" element={<FormDemo />} />
      <Route
        path="/me"
        element={
          <ProtectedRoute roles={["mahasiswa"]}>
            <BerandaMahasiswa />
          </ProtectedRoute>
        }
      />
      <Route
        path="/me/pendaftaran"
        element={
          <ProtectedRoute roles={["mahasiswa"]}>
            <FormulirPage />
          </ProtectedRoute>
        }
      />
      <Route
        path="/me/pengalaman"
        element={
          <ProtectedRoute roles={["mahasiswa"]}>
            <PengalamanKerjaPage />
          </ProtectedRoute>
        }
      />
      <Route
        path="/me/asesmen"
        element={
          <ProtectedRoute roles={["mahasiswa"]}>
            <AsesmenSayaPage />
          </ProtectedRoute>
        }
      />
      <Route
        path="/me/berkas"
        element={
          <ProtectedRoute roles={["mahasiswa"]}>
            <BerkasSayaPage />
          </ProtectedRoute>
        }
      />
      <Route
        path="/pendaftaran"
        element={
          <ProtectedRoute roles={["dosen", "ka_prodi", "admin", "superadmin"]}>
            <DaftarPendaftaranPage />
          </ProtectedRoute>
        }
      />
      <Route
        path="/pendaftaran/:id"
        element={
          <ProtectedRoute roles={["dosen", "ka_prodi", "admin", "superadmin"]}>
            <DetailPendaftaranPage />
          </ProtectedRoute>
        }
      />
      <Route
        path="/pendaftaran/:id/asesmen"
        element={
          <ProtectedRoute roles={["dosen", "ka_prodi", "admin", "superadmin"]}>
            <AsesmenMasukPage />
          </ProtectedRoute>
        }
      />
      <Route
        path="/admin/users"
        element={
          <ProtectedRoute roles={["admin", "superadmin"]}>
            <ManajemenUserPage />
          </ProtectedRoute>
        }
      />
      <Route path="*" element={<NotFoundPage />} />
    </Routes>
  )
}

export default AppRoutes
