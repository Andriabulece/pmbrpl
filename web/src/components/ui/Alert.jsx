const TYPE_CLASS = {
  success: "bg-green-50 text-green-800 border border-green-200",
  error: "bg-red-50 text-red-800 border border-red-200",
  info: "bg-blue-50 text-blue-800 border border-blue-200",
}

export default function Alert({ type = "error", children, onClose }) {
  if (!children) return null

  return (
    <div className={`rounded-md px-4 py-3 text-sm ${TYPE_CLASS[type] ?? TYPE_CLASS.error}`}>
      {children}
      {onClose && (
        <button type="button" onClick={onClose} className="ml-3 font-medium underline">
          Tutup
        </button>
      )}
    </div>
  )
}
