import { Fragment, useState } from 'react'
import { SquarePen, Trash } from 'lucide-react'
import type { components } from '../api/schema'
import { NotesButton, NotesRow } from '../components/RowNotes.tsx'
import PersonForm from './PersonForm.tsx'
import { useDeletePerson, usePeople } from './usePeople.ts'

type Person = components['schemas']['Person']

function PersonList() {
  const [editingId, setEditingId] = useState<number>()
  const [openNotes, setOpenNotes] = useState<Set<number>>(new Set())
  const { data, isPending, error } = usePeople()
  const remove = useDeletePerson()

  function toggleNotes(id: number) {
    setOpenNotes((open) => {
      const next = new Set(open)
      if (!next.delete(id)) next.add(id)
      return next
    })
  }

  function handleDelete(person: Person) {
    if (window.confirm(`Delete ${person.name}?`)) {
      remove.mutate(person.id)
    }
  }

  if (isPending) return <p className="text-gray-500">Loading people...</p>
  if (error) return <p className="text-red-600">Could not load people: {error.message}</p>
  if (data.length === 0) return <p className="text-gray-500">No people yet.</p>

  return (
    <>
      {remove.error && <p className="text-red-600">Could not delete: {remove.error.message}</p>}
      <table className="w-full text-left">
        <thead className="border-b text-sm text-gray-500">
          <tr>
            <th className="py-2 font-medium">Name</th>
            <th className="py-2 font-medium">Company</th>
            <th className="py-2 font-medium">Email</th>
            <th className="py-2 font-medium">Phone</th>
            <th className="py-2 font-medium">LinkedIn</th>
            <th className="py-2" />
          </tr>
        </thead>
        <tbody>
          {data.map((person) => {
            if (person.id === editingId) {
              return (
                <tr key={person.id} className="border-b last:border-0">
                  <td colSpan={6}>
                    <PersonForm person={person} onDone={() => setEditingId(undefined)} />
                  </td>
                </tr>
              )
            }

            // Undefined while closed, so cleared notes never leave an empty row
            const shownNotes = openNotes.has(person.id) ? person.notes : undefined
            const notesOpen = shownNotes != null

            return (
              <Fragment key={person.id}>
                <tr className={notesOpen ? '' : 'border-b last:border-0'}>
                  <td className="py-2">
                    {person.name}
                    {person.is_referrer && (
                      <span className="ml-2 rounded bg-green-100 px-1.5 py-0.5 text-xs text-green-800">Referrer</span>
                    )}
                  </td>
                  <td className="py-2">{person.company?.name ?? '-'}</td>
                  <td className="py-2">
                    {person.email ? (
                      <a href={`mailto:${person.email}`} className="underline">
                        {person.email}
                      </a>
                    ) : (
                      '-'
                    )}
                  </td>
                  <td className="py-2">
                    {person.phone ? (
                      <a href={`tel:${person.phone}`} className="underline">
                        {person.phone}
                      </a>
                    ) : (
                      '-'
                    )}
                  </td>
                  <td className="py-2">
                    {person.linkedin_url ? (
                      <a href={person.linkedin_url} target="_blank" rel="noopener noreferrer" className="underline">
                        Profile
                      </a>
                    ) : (
                      '-'
                    )}
                  </td>
                  <td className="py-2 text-right whitespace-nowrap">
                    {person.notes != null && <NotesButton open={notesOpen} onToggle={() => toggleNotes(person.id)} />}
                    <button
                      type="button"
                      onClick={() => setEditingId(person.id)}
                      title="Edit"
                      className="rounded p-1 hover:bg-gray-100"
                    >
                      <SquarePen className="size-4" />
                    </button>
                    <button
                      type="button"
                      onClick={() => handleDelete(person)}
                      disabled={remove.isPending}
                      title="Delete"
                      className="rounded p-1 hover:bg-gray-100 disabled:opacity-50"
                    >
                      <Trash className="size-4" />
                    </button>
                  </td>
                </tr>
                {shownNotes != null && <NotesRow notes={shownNotes} colSpan={6} />}
              </Fragment>
            )
          })}
        </tbody>
      </table>
    </>
  )
}

export default PersonList
