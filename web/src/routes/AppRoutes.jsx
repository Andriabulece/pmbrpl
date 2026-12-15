import { Route, Routes } from "react-router-dom"
import ProtectedRoute from "../components/common/ProtectedRoute"
import ProgramStudiList from "../pages/public/ProgramStudiList"
import NotFoundPage from "../pages/public/NotFoundPage"
import LoginPage from "../pages/auth/LoginPage"
import RegisterPage from "../pages/auth/RegisterPage"
import KomponenDemo from "../pages/public/KomponenDemo"
import FormDemo from "../pages/public/FormDemo"

const Page = ({ children }) => <div className="p-6">{children}</div>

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
        path="/me/pendaftaran"
        element={
          <ProtectedRoute roles={["mahasiswa"]}>
            <Page>Formulir Pendaftaran</Page>
          </ProtectedRoute>
        }
      />
      <Route
        path="/pendaftaran"
        element={
          <ProtectedRoute roles={["dosen", "ka_prodi", "admin", "superadmin"]}>
            <Page>Daftar Pendaftaran</Page>
          </ProtectedRoute>
        }
      />
      <Route path="*" element={<NotFoundPage />} />
    </Routes>
  )
}

export default AppRoutes
