import Badge from "../../components/ui/Badge"
import Alert from "../../components/ui/Alert"
import Card from "../../components/ui/Card"
import Table from "../../components/ui/Table"
import Button from "../../components/ui/Button"
import LoadingSpinner from "../../components/ui/LoadingSpinner"
import { STATUS_PENDAFTARAN } from "../../utils/constants"

const columns = [
  { key: "nama", label: "Nama" },
  { key: "prodi", label: "Program Studi" },
]

const data = [
  { id: 1, nama: "Budi", prodi: "Informatika" },
  { id: 2, nama: "Siti", prodi: "Sistem Informasi" },
  { id: 3, nama: "Agus", prodi: "Magister Informatika" },
]

const KomponenDemo = () => {
  return (
    <div className="max-w-3xl mx-auto p-6 space-y-6">
      <Card title="Badge">
        <div className="flex flex-wrap gap-2">
          {Object.values(STATUS_PENDAFTARAN).map((status) => (
            <Badge key={status} status={status} />
          ))}
        </div>
      </Card>

      <Card title="Alert">
        <div className="space-y-3">
          <Alert type="success">Operasi berhasil.</Alert>
          <Alert type="error">Terjadi kesalahan.</Alert>
          <Alert type="info">Informasi penting.</Alert>
        </div>
      </Card>

      <Card title="Tabel dan Tombol">
        <Table columns={columns} data={data} />
        <div className="flex gap-2 mt-4">
          <Button>Simpan</Button>
          <Button variant="secondary" loading>
            Batal
          </Button>
        </div>
      </Card>

      <Card title="Loading">
        <LoadingSpinner />
      </Card>
    </div>
  )
}

export default KomponenDemo
