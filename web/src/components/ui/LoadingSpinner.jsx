export default function LoadingSpinner({ text = "Memuat..." }) {
  return (
    <div className="flex items-center justify-center py-8 text-gray-500 text-sm">{text}</div>
  )
}
