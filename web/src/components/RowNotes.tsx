import { StickyNote } from 'lucide-react'

// NotesButton opens and closes the notes row of a table row.
export function NotesButton({ open, onToggle }: { open: boolean; onToggle: () => void }) {
  return (
    <button
      type="button"
      onClick={onToggle}
      title={open ? 'Hide notes' : 'Show notes'}
      aria-expanded={open}
      className={`rounded p-1 hover:bg-gray-100 ${open ? 'bg-gray-100' : ''}`}
    >
      <StickyNote className="size-4" />
    </button>
  )
}

// NotesRow shows notes as a full-width table row under the row they belong to.
export function NotesRow({ notes, colSpan }: { notes: string; colSpan: number }) {
  return (
    <tr className="border-b last:border-0">
      <td colSpan={colSpan} className="pb-2">
        {/* Zero width keeps the notes out of the column sizing, so opening them does not move the columns */}
        <div className="w-0 min-w-full text-sm wrap-break-word whitespace-pre-wrap text-gray-700">{notes}</div>
      </td>
    </tr>
  )
}
