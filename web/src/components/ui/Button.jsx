const VARIANT_CLASS = {
  primary: "bg-blue-600 text-white hover:bg-blue-700 disabled:opacity-50",
  secondary: "bg-white border border-gray-300 text-gray-700 hover:bg-gray-50 disabled:opacity-50",
  danger: "bg-red-600 text-white hover:bg-red-700 disabled:opacity-50",
}

export default function Button({
  type = "button",
  variant = "primary",
  disabled,
  loading = false,
  children,
  ...props
}) {
  return (
    <button
      type={type}
      disabled={disabled || loading}
      className={`inline-flex justify-center rounded-md px-4 py-2 text-sm font-medium focus:outline-none ${
        VARIANT_CLASS[variant] ?? VARIANT_CLASS.primary
      }`}
      {...props}
    >
      {loading ? "Memuat..." : children}
    </button>
  )
}
