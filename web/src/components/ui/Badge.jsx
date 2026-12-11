import { STATUS_COLOR, STATUS_LABEL } from "../../utils/constants"

export default function Badge({ status }) {
  return (
    <span
      className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ${
        STATUS_COLOR[status] ?? STATUS_COLOR.draft
      }`}
    >
      {STATUS_LABEL[status] ?? status}
    </span>
  )
}
