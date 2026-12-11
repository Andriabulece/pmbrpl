const FIELD_CLASS =
  "mt-1 block w-full rounded-md border border-gray-300 px-3 py-2 shadow-sm focus:border-blue-500 focus:ring-blue-500"

export default function FileUploadField({
  label,
  name,
  register,
  errors,
  accept,
  required = false,
  hint,
  ...props
}) {
  const error = errors?.[name]?.message

  return (
    <div>
      <label htmlFor={name} className="block text-sm font-medium text-gray-700">
        {label}
        {required && <span className="text-red-600"> *</span>}
      </label>
      <input
        id={name}
        type="file"
        accept={accept}
        className={FIELD_CLASS}
        {...register(name)}
        {...props}
      />
      {hint && <p className="mt-1 text-xs text-gray-500">{hint}</p>}
      {error && <p className="mt-1 text-sm text-red-600">{error}</p>}
    </div>
  )
}
