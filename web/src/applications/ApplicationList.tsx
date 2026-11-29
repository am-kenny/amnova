import { useQuery } from '@tanstack/react-query'
import { api, ProblemError } from '../api/client.ts'
import type { components } from '../api/schema'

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
            <td className="py-2">{app.company}</td>
            <td className="py-2">{app.role}</td>
            <td className="py-2">{statusLabels[app.status]}</td>
            <td className="py-2">{app.applied_at ? dateFormat.format(new Date(app.applied_at)) : '-'}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}

export default ApplicationList
