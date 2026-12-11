import { createContext, useCallback, useEffect, useMemo, useState } from "react"
import api from "../api/client"
import * as authApi from "../api/authApi"

export const AuthContext = createContext(null)

const normalizeUser = (data) => {
  if (!data) return null
  const u = data.user ?? data
  return {
    id: u.id,
    name: u.name ?? u.nama_lengkap,
    username: u.username,
    email: u.email,
    role: u.role ?? data.role,
  }
}

export const AuthProvider = ({ children }) => {
  const [user, setUser] = useState(null)
  const [loading, setLoading] = useState(true)

  const setSession = useCallback((token, nextUser) => {
    if (token) {
      localStorage.setItem("token", token)
    }
    setUser(normalizeUser(nextUser))
  }, [])

  const login = useCallback(
    async (email, password) => {
      const data = await authApi.login(email, password)
      setSession(data.token, data)
      return data
    },
    [setSession]
  )

  const logout = useCallback(() => {
    authApi.logout()
    setUser(null)
  }, [])

  useEffect(() => {
    const token = localStorage.getItem("token")
    if (!token) {
      setLoading(false)
      return
    }

    let active = true

    api
      .get("/auth/me")
      .then(({ data }) => {
        if (active) setUser(normalizeUser(data))
      })
      .catch(() => {
        localStorage.removeItem("token")
        if (active) setUser(null)
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [])

  const value = useMemo(
    () => ({ user, loading, login, logout, setSession }),
    [user, loading, login, logout, setSession]
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
