import api from "./client"

// Backend menaruh role di level atas respons login, bukan di dalam objek user.
const withRole = (data) => {
  if (!data?.user) return data
  return {
    ...data,
    user: { ...data.user, role: data.user.role ?? data.role },
  }
}

export const login = async (username, password) => {
  const { data } = await api.post("/auth/login", { username, password })
  return withRole(data)
}

export const register = async (payload) => {
  const { data } = await api.post("/auth/register", payload)
  return data
}

export const logout = () => {
  localStorage.removeItem("token")
}
