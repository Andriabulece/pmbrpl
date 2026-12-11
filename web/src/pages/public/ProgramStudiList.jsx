import Card from "../../components/ui/Card"
import { PROGRAM_STUDI } from "../../utils/constants"

const ProgramStudiList = () => {
  return (
    <div className="max-w-5xl mx-auto p-6">
      <h1 className="text-2xl font-bold text-gray-900 mb-6">Program Studi</h1>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {PROGRAM_STUDI.map((prodi) => (
          <Card key={prodi.kode}>
            <div className="text-3xl font-bold text-blue-600">{prodi.kode}</div>
            <div className="mt-2 text-gray-700">{prodi.nama}</div>
          </Card>
        ))}
      </div>
    </div>
  )
}

export default ProgramStudiList
