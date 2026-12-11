import { useState } from "react"
import PendaftaranForm from "../../components/forms/PendaftaranForm"
import Card from "../../components/ui/Card"
import Button from "../../components/ui/Button"

const FormDemo = () => {
  const [disabled, setDisabled] = useState(false)
  const [submitted, setSubmitted] = useState(null)

  const onSubmit = (data) => {
    setSubmitted(data)
  }

  return (
    <div className="max-w-3xl mx-auto p-6 space-y-6">
      <Card title="Form Demo">
        <div className="mb-4">
          <Button variant="secondary" onClick={() => setDisabled((value) => !value)}>
            {disabled ? "Aktifkan Form" : "Nonaktifkan Form"}
          </Button>
        </div>
        <PendaftaranForm onSubmit={onSubmit} disabled={disabled} />
      </Card>
      {submitted && (
        <Card title="Data Formulir">
          <pre className="text-sm whitespace-pre-wrap">{JSON.stringify(submitted, null, 2)}</pre>
        </Card>
      )}
    </div>
  )
}

export default FormDemo
