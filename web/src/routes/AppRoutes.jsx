import { Route, Routes } from "react-router-dom"
import ProtectedRoute from "../components/common/ProtectedRoute"
import KomponenDemo from "../pages/public/KomponenDemo"
import FormDemo from "../pages/public/FormDemo"

const Page = ({ children }) => <div className="p-6">{children}</div>

const AppRoutes = () => {
  return (
    <Routes>
      <Route path="/" element={<Page>Beranda</Page>} />
      <Route path="/login" element={<Page>Login</Page>} />
      <Route path="/register" element={<Page>Register</Page>} />
      <Route path="/program-studi" element={<Page>Program Studi</Page>} />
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
      <Route path="*" element={<Page>404</Page>} />
    </Routes>
  )
}

export default AppRoutes
