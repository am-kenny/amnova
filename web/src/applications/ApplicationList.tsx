import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, ProblemError } from '../api/client.ts'
import type { components } from '../api/schema'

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

function StatusSelect({ application }: { application: Application }) {
  const queryClient = useQueryClient()
  const mutation = useMutation({
    mutationFn: async (next: Status) => {
      const { data, error } = await api.PATCH('/applications/{id}', {
        params: { path: { id: application.id } },
        body: { status: next },
      })
      if (error) throw new ProblemError(error)
      return data
    },
    // Put the updated application into the cached list, no refetch needed
    onSuccess: (updated) => {
      queryClient.setQueryData<Application[]>(['applications'], (apps) =>
        apps?.map((app) => (app.id === updated.id ? updated : app)),
      )
    },
  })

  // Show the picked status while the request runs
  const selected = mutation.isPending ? mutation.variables : application.status

  function handleChange(next: Status) {
    const clearsDate = next === 'saved' && application.applied_at != null
    if (clearsDate && !window.confirm('Move back to Saved? This clears the applied date.')) {
      return
    }
    mutation.mutate(next)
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

function ApplicationList() {
  const { data, isPending, error } = useQuery({
    queryKey: ['applications'],
    queryFn: async () => {
      const { data, error } = await api.GET('/applications')
      if (error) throw new ProblemError(error)
      return data
    },
  })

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
        </tr>
      </thead>
      <tbody>
        {data.map((app) => (
          <tr key={app.id} className="border-b last:border-0">
            <td className="py-2">{app.company.name}</td>
            <td className="py-2">{app.role}</td>
            <td className="py-2">
              <StatusSelect application={app} />
            </td>
            <td className="py-2">{app.applied_at ? dateFormat.format(new Date(app.applied_at)) : '-'}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}

export default ApplicationList
