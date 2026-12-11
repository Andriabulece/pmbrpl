import { BrowserRouter } from "react-router-dom"
import NavBar from "./components/common/NavBar"
import Footer from "./components/common/Footer"
import AppRoutes from "./routes/AppRoutes"
import { AuthProvider } from "./context/AuthContext"

function App() {
  return (
    <AuthProvider>
      <BrowserRouter>
        <div className="min-h-screen flex flex-col">
          <NavBar />
          <main className="flex-1">
            <AppRoutes />
          </main>
          <Footer />
        </div>
      </BrowserRouter>
    </AuthProvider>
  )
}

export default App
