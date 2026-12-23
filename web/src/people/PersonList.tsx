import { useState } from 'react'
import { SquarePen } from 'lucide-react'
import PersonForm from './PersonForm.tsx'
import { usePeople } from './usePeople.ts'

function PersonList() {
  const [editingId, setEditingId] = useState<number>()
  const { data, isPending, error } = usePeople()

  if (isPending) return <p className="text-gray-500">Loading people...</p>
  if (error) return <p className="text-red-600">Could not load people: {error.message}</p>
  if (data.length === 0) return <p className="text-gray-500">No people yet.</p>

  return (
    <table className="w-full text-left">
      <thead className="border-b text-sm text-gray-500">
        <tr>
          <th className="py-2 font-medium">Name</th>
          <th className="py-2 font-medium">Company</th>
          <th className="py-2 font-medium">Email</th>
          <th className="py-2 font-medium">Phone</th>
          <th className="py-2 font-medium">LinkedIn</th>
          <th className="py-2 font-medium">Notes</th>
          <th className="py-2" />
        </tr>
      </thead>
      <tbody>
        {data.map((person) =>
          person.id === editingId ? (
            <tr key={person.id} className="border-b last:border-0">
              <td colSpan={7}>
                <PersonForm person={person} onDone={() => setEditingId(undefined)} />
              </td>
            </tr>
          ) : (
            <tr key={person.id} className="border-b last:border-0">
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
              <td className="max-w-xs truncate py-2" title={person.notes}>
                {person.notes ?? '-'}
              </td>
              <td className="py-2 text-right">
                <button
                  type="button"
                  onClick={() => setEditingId(person.id)}
                  title="Edit"
                  className="rounded p-1 hover:bg-gray-100"
                >
                  <SquarePen className="size-4" />
                </button>
              </td>
            </tr>
          ),
        )}
      </tbody>
    </table>
  )
}

export default PersonList
