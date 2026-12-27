import { useQuery } from '@tanstack/react-query'
import { Fragment, useState } from 'react'
import { SquarePen, StickyNote, Trash } from 'lucide-react'
import { api, ProblemError } from '../api/client.ts'
import type { components } from '../api/schema'
import ApplicationEditForm from './ApplicationEditForm.tsx'
import { fullDays } from './dates.ts'
import PostingLinks from './PostingLinks.tsx'
import { useUpdateApplication } from './useUpdateApplication.ts'
import { useDeleteApplication } from './useDeleteApplication.ts'

type Application = components['schemas']['Application']
type Status = components['schemas']['Status']

const statusLabels: Record<Status, string> = {
  saved: 'Saved',
  applied: 'Applied',
  interviewing: 'Interviewing',
  offer: 'Offer',
  accepted: 'Accepted',
  rejected: 'Rejected',
  no_response: 'No response',
}

const dateFormat = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium' })

const staleAfterDays = 14

// AppliedDate shows when the application was sent and hints if it is stale.
function AppliedDate({ application, now }: { application: Application; now: number }) {
  if (!application.applied_at) return '-'

  const days = fullDays(application.applied_at, now)
  const stale = application.status === 'applied' && days >= staleAfterDays

  return (
    <>
      {dateFormat.format(new Date(application.applied_at))}
      {stale && (
        <span title={`No reply for ${days} days`} className="ml-2 text-sm text-amber-700">
          {days}d
        </span>
      )}
    </>
  )
}

function StatusSelect({ application }: { application: Application }) {
  const mutation = useUpdateApplication(application.id)

  // Show the picked status while the request runs
  const selected = mutation.isPending ? mutation.variables.status : application.status

  function handleChange(next: Status) {
    const clearsDate = next === 'saved' && application.applied_at != null
    if (clearsDate && !window.confirm('Move back to Saved? This clears the applied date.')) {
      return
    }
    mutation.mutate({ status: next })
  }

  return (
    <>
      <select
        value={selected}
        disabled={mutation.isPending}
        // The options only hold statuses, so the value is one
        onChange={(event) => handleChange(event.target.value as Status)}
        className="rounded border px-2 py-1"
      >
        {Object.entries(statusLabels).map(([value, label]) => (
          <option key={value} value={value}>
            {label}
          </option>
        ))}
      </select>
      {mutation.error && <p className="text-sm text-red-600">{mutation.error.message}</p>}
    </>
  )
}

function DeleteButton({ application }: { application: Application }) {
  const mutation = useDeleteApplication()

  function handleClick() {
    if (window.confirm(`Delete ${application.role} at ${application.company.name}?`)) {
      mutation.mutate(application.id)
    }
  }

  return (
    <>
      <button
        type="button"
        onClick={handleClick}
        disabled={mutation.isPending}
        title="Delete"
        className="rounded p-1 hover:bg-gray-100 disabled:opacity-50"
      >
        <Trash className="size-4" />
      </button>
      {mutation.error && <p className="text-sm text-red-600">{mutation.error.message}</p>}
    </>
  )
}

function ApplicationList() {
  const [editingId, setEditingId] = useState<number>()
  const [openNotes, setOpenNotes] = useState<Set<number>>(new Set())
  const { data, dataUpdatedAt, isPending, error } = useQuery({
    queryKey: ['applications'],
    queryFn: async () => {
      const { data, error } = await api.GET('/applications')
      if (error) throw new ProblemError(error)
      return data
    },
  })

  function toggleNotes(id: number) {
    setOpenNotes((open) => {
      const next = new Set(open)
      if (!next.delete(id)) next.add(id)
      return next
    })
  }

  if (isPending) return <p className="text-gray-500">Loading applications...</p>
  if (error) return <p className="text-red-600">Could not load applications: {error.message}</p>
  if (data.length === 0) return <p className="text-gray-500">No applications yet.</p>

  return (
    <table className="w-full text-left">
      <thead className="border-b text-sm text-gray-500">
        <tr>
          <th className="py-2 font-medium">Company</th>
          <th className="py-2 font-medium">Role</th>
          <th className="py-2 font-medium">Status</th>
          <th className="py-2 font-medium">Applied</th>
          <th className="py-2 font-medium">Referred by</th>
          <th className="py-2 font-medium">Links</th>
          <th className="py-2" />
        </tr>
      </thead>
      <tbody>
        {data.map((app) => {
          if (app.id === editingId) {
            return (
              <tr key={app.id} className="border-b last:border-0">
                <td colSpan={7}>
                  <ApplicationEditForm application={app} onDone={() => setEditingId(undefined)} />
                </td>
              </tr>
            )
          }

          const notesOpen = app.notes != null && openNotes.has(app.id)

          return (
            <Fragment key={app.id}>
              <tr className={notesOpen ? '' : 'border-b last:border-0'}>
                <td className="py-2">{app.company.name}</td>
                <td className="py-2">{app.role}</td>
                <td className="py-2">
                  <StatusSelect application={app} />
                </td>
                <td className="py-2">
                  <AppliedDate application={app} now={dataUpdatedAt} />
                </td>
                <td className="py-2">{app.referred_by?.name ?? '-'}</td>
                <td className="py-2">
                  <PostingLinks postings={app.postings} />
                </td>
                <td className="py-2 text-right whitespace-nowrap">
                  {app.notes != null && (
                    <button
                      type="button"
                      onClick={() => toggleNotes(app.id)}
                      title={notesOpen ? 'Hide notes' : 'Show notes'}
                      aria-expanded={notesOpen}
                      className={`rounded p-1 hover:bg-gray-100 ${notesOpen ? 'bg-gray-100' : ''}`}
                    >
                      <StickyNote className="size-4" />
                    </button>
                  )}
                  <button
                    type="button"
                    onClick={() => setEditingId(app.id)}
                    title="Edit"
                    className="rounded p-1 hover:bg-gray-100"
                  >
                    <SquarePen className="size-4" />
                  </button>
                  <DeleteButton application={app} />
                </td>
              </tr>
              {notesOpen && (
                <tr className="border-b last:border-0">
                  <td colSpan={7} className="pb-2">
                    <div className="w-0 min-w-full text-sm wrap-break-word whitespace-pre-wrap text-gray-700">
                      {app.notes}
                    </div>
                  </td>
                </tr>
              )}
            </Fragment>
          )
        })}
      </tbody>
    </table>
  )
}

export default ApplicationList
