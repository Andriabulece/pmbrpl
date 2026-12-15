import { useNavigate } from "react-router-dom"
import Button from "./Button"

export default function BackButton({ className = "" }) {
  const navigate = useNavigate()
  const canGoBack = navigate(-1) !== undefined

  return (
    <Button
      variant="link"
      onClick={() => canGoBack && navigate(-1)}
      className={className}
      disabled={!canGoBack}
    >
      Kembali
    </Button>
  )
}
