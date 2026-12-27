function NotesField({ notes, error }: { notes?: string; error?: string }) {
  return (
    <label className="flex w-full flex-col gap-1 text-sm">
      Notes
      <textarea name="notes" rows={2} defaultValue={notes} className="rounded border px-2 py-1" />
      {error && <span className="text-red-600">{error}</span>}
    </label>
  )
}

export default NotesField
