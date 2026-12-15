import { useState } from "react"
import { Link, useNavigate } from "react-router-dom"
import { useAuth } from "../../hooks/useAuth"

const NavBar = () => {
  const navigate = useNavigate()
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false)
  const { user, logout } = useAuth()

  const toggleMenu = () => setMobileMenuOpen(!mobileMenuOpen)

  const handleLogout = () => {
    logout()
    navigate("/login")
  }

  return (
    <nav className="bg-white border-b border-gray-200 sticky top-0 z-50">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex items-center justify-between h-16">
          <div className="flex items-center">
            <Link to="/" className="flex items-center">
              <div className="h-10 w-10 rounded-lg bg-blue-600 flex items-center justify-center mr-3">
                <svg className="h-6 w-6 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M13 10V3L4 14h7v7l9-11h-7z" />
                </svg>
              </div>
              <h1 className="text-xl font-bold text-gray-900">PMB RPL</h1>
            </Link>
          </div>

          {/* Desktop Navigation Links */}
          <div className="hidden sm:block items-center gap-8">
            {user ? (
              <div className="flex items-center gap-4">
                <Link to="/program-studi" className="text-gray-600 hover:text-blue-600 transition">
                  Program Studi
                </Link>
                <Link to="/me/pendaftaran" className="text-gray-600 hover:text-blue-600 transition">
                  <svg className="h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2m2 4h8m0 0h8m0 0-2.586-1.707A5.5 5.5 0 0115 11a5.5 5.5 0 011 3.552l-2.318 1.763c.118.381.17.832.17 1.283v1a2 2 0 01-2 2h-2.31c-.369 0-.718.07-1.038.193l1.842.687a3.75 3.75 0 00.615 1.853l-1.825 2.535a3.75 3.75 0 00-.338.918l-.256.165a2.25 2.25 0 01-.979.066l-.693-.055a5.004 5.004 0 01-4.503-.28l-.098-.32a2.75 2.75 0 00-.455-1.05l-.047-.172c-.379-.156-.673-.385-.893-.527" />
                  </svg>
                  Formulir Saya
                </Link>
                <Link to="/pendaftaran?status=diajukan" className="text-gray-600 hover:text-blue-600 transition">
                  <svg className="h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 00-2-2H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2H9z" />
                  </svg>
                  Daftar Pendaftaran
                </Link>
                <span className="text-gray-600 text-sm">
                  Selamat datang, {user.name || user.username}
                </span>
                <button
                  onClick={handleLogout}
                  className="hidden sm:inline-flex items-center rounded-md px-3 py-1.5 text-sm font-medium text-blue-600 bg-blue-50 hover:bg-blue-100"
                >
                  Logout
                </button>
              </div>
            ) : (
              <div className="flex items-center gap-2">
                <Link to="/program-studi" className="text-gray-600 hover:text-blue-600 transition px-3 py-1 rounded text-sm">
                  Program Studi
                </Link>
                <Link to="/login" className="text-gray-600 hover:text-blue-600 transition px-3 py-1 rounded text-sm">Masuk</Link>
                <Link to="/register" className="bg-blue-600 text-white px-3 py-1 rounded text-sm">Daftar</Link>
              </div>
            )}
          </div>

          {/* Mobile Menu Button */}
          <button
            onClick={toggleMenu}
            className="sm:hidden p-2"
            aria-controls="mobile-menu"
            aria-expanded={mobileMenuOpen}
            aria-label="Buka menu navigasi"
          >
            <svg className="h-6 w-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M4 6h16M4 12h16M4 18h16" />
            </svg>
          </button>
        </div>
      </div>

      {/* Mobile Menu */}
      {mobileMenuOpen && (
        <div id="mobile-menu" className="sm:hidden bg-white py-2 border-t border-gray-200">
          {user ? (
            <div className="flex flex-col">
              <Link to="/program-studi" className="block py-2 px-4 text-gray-700 hover:text-blue-600 transition">
                Program Studi
              </Link>
              <Link to="/me/pendaftaran" className="block py-2 px-4 text-gray-700 hover:text-blue-600 transition">
                <svg className="h-5 w-5 mr-2 inline" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2m2 4h8m0 0h8m0 0-2.586-1.707A5.5 5.5 0 0115 11a5.5 5.5 0 011 3.552l-2.318 1.763c.118.381.17.832.17 1.283v1a2 2 0 01-2 2h-2.31c-.369 0-.718.07-1.038.193l1.842.687a3.75 3.75 0 00.615 1.853l-1.825 2.535a3.75 3.75 0 00-.338.918l-.256.165a2.25 2.25 0 01-.979.066l-.693-.055a5.004 5.004 0 01-4.503-.28l-.098-.32a2.75 2.75 0 00-.455-1.05l-.047-.172c-.379-.156-.673-.385-.893-.527" />
                </svg>
                Formulir Saya
              </Link>
              <Link to="/pendaftaran?status=diajukan" className="block py-2 px-4 text-gray-700 hover:text-blue-600 transition">
                <svg className="h-5 w-5 mr-2 inline" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 00-2-2H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2H9z" />
                </svg>
                Daftar Pendaftaran
              </Link>
              <div className="flex items-center gap-3 px-4 py-2">
                <span className="text-gray-600 text-sm">
                  Selamat datang, {user.name || user.username}
                </span>
                <button
                  onClick={handleLogout}
                  className="text-blue-600 text-sm hover:underline"
                >
                  Logout
                </button>
              </div>
            </div>
          ) : (
            <div className="flex flex-col">
              <Link to="/program-studi" className="block py-2 px-4 text-gray-700 hover:text-blue-600 transition">
                Program Studi
              </Link>
              <Link to="/login" className="block py-2 px-4 hover:bg-gray-100">
                <svg className="h-5 w-5 mr-2 inline" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M8 10h.8a2 2 0 012 0v5a2 2 0 01-2.147 1.554l3.246-2.124a2 2 0 01-.611-2.011l-3.246 2.123A2 2 0 018 10zM10 15l2.25-1.566a.75.75 0 011.063-.44l1.526 1.06a.75.75 0 01.43 1.33l-1.526 1.059a.75.75 0 01.939-.131l-1.526-1.059a.75.75 0 01-.44-1.06L10 15zm-7.5 0a2.5 2.5 0 100-5 2.5 2.5 0 000 5z" />
                </svg>
                Masuk
              </Link>
              <Link to="/register" className="block py-2 px-4 bg-blue-600 text-white hover:bg-blue-700">
                <svg className="h-5 w-5 mr-2 inline" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M8 10h.8a2 2 0 012 0v5a2 2 0 01-2.147 1.554l3.246-2.124a2 2 0 01-.611-2.011l-3.246 2.123A2 2 0 018 10zM10 15l2.25-1.566a.75.75 0 011.063-.44l1.526 1.06a.75.75 0 01.43 1.33l-1.526 1.059a.75.75 0 01.939-.131l-1.526-1.059a.75.75 0 01-.44-1.06L10 15zm-7.5 0a2.5 2.5 0 100-5 2.5 2.5 0 000 5z" />
                </svg>
                Daftar
              </Link>
            </div>
          )}
        </div>
      )}
    </nav>
  )
}

export default NavBar
