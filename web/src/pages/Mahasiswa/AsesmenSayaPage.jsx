import { useEffect, useState } from "react"
import Card from "../../components/ui/Card"
import Alert from "../../components/ui/Alert"
import LoadingSpinner from "../../components/ui/LoadingSpinner"
import BackButton from "../../components/ui/BackButton"
import { getMyAsesmen } from "../../api/pendaftaranApi"

const AsesmenSayaPage = () => {
  const [items, setItems] = useState([])
  const [loading, setLoading] = useState(true)
  const [unavailable, setUnavailable] = useState(false)

  useEffect(() => {
    let active = true

    getMyAsesmen()
      .then((data) => {
        if (!active) return
        setItems(data ?? [])
        setUnavailable(!data || data.length === 0)
      })
      .catch(() => {
        if (active) setUnavailable(true)
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [])

  return (
    <div className="max-w-3xl mx-auto p-6">
      <BackButton />
      <Card title="Hasil Asesmen">
        {loading ? (
          <LoadingSpinner />
        ) : unavailable ? (
          <Alert type="info">Hasil asesmen belum tersedia.</Alert>
        ) : (
          <div className="space-y-3">
            {items.map((item) => (
              <div
                key={item.id}
                className="rounded-md border border-gray-200 px-4 py-3 flex items-center justify-between"
              >
                <div>
                  <div className="text-sm font-medium text-gray-800">{item.nama_assesmen}</div>
                  {item.catatan && <div className="text-xs text-gray-500">{item.catatan}</div>}
                </div>
                <div className="text-lg font-semibold text-blue-600">{item.nilai}</div>
              </div>
            ))}
          </div>
        )}
      </Card>
    </div>
  )
}

export default AsesmenSayaPage
