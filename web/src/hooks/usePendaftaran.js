import { useCallback, useEffect, useState } from "react"
import { getMyPendaftaran } from "../api/pendaftaranApi"

export const usePendaftaran = () => {
  const [data, setData] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)

  const fetchData = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const result = await getMyPendaftaran()
      setData(result)
    } catch (err) {
      if (err.response?.status === 404) {
        setData(null)
      } else {
        setError(err.response?.data?.error ?? err.response?.data?.message ?? "Gagal memuat pendaftaran.")
      }
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchData()
  }, [fetchData])

  return { data, loading, error, refetch: fetchData }
}
