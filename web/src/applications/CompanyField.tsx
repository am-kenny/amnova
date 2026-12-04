import { useQuery } from '@tanstack/react-query'
import { api, ProblemError } from '../api/client.ts'
import type { components } from '../api/schema'

type CompanyRef = components['schemas']['CompanyRef']

// CompanyField picks a company and submits its id as company_id.
function CompanyField({ company, error }: { company: CompanyRef; error?: string }) {
  const companies = useQuery({
    queryKey: ['companies'],
    queryFn: async () => {
      const { data, error } = await api.GET('/companies')
      if (error) throw new ProblemError(error)
      return data
    },
  })

  // Until the list loads, offer the current company so the select shows it
  const options = companies.data ?? [company]

  return (
    <label className="flex flex-col gap-1 text-sm">
      Company
      <select name="company_id" defaultValue={company.id} className="rounded border px-2 py-1">
        {options.map((c) => (
          <option key={c.id} value={c.id}>
            {c.name}
          </option>
        ))}
      </select>
      {companies.error && <span className="text-red-600">Could not load companies: {companies.error.message}</span>}
      {error && <span className="text-red-600">{error}</span>}
    </label>
  )
}

export default CompanyField
