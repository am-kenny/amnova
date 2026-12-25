import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { api, ProblemError } from '../api/client.ts'
import type { components } from '../api/schema'
import Combobox from '../components/Combobox.tsx'
import { useCompanies } from './useCompanies.ts'

type CompanyRef = components['schemas']['CompanyRef']

type Props = {
  company?: CompanyRef
  error?: string
  optional?: boolean
  onPick?: (company?: CompanyRef) => void
}

// CompanyField finds a company while typing or adds a new one, and submits
// the picked company's id as company_id, empty until one is picked.
// An optional field also clears the company when it is left empty.
function CompanyField({ company, error, optional, onPick }: Props) {
  const queryClient = useQueryClient()
  const companies = useCompanies()
  const [picked, setPicked] = useState(company)

  function pick(c?: CompanyRef) {
    setPicked(c)
    onPick?.(c)
  }

  const create = useMutation({
    mutationFn: async (name: string) => {
      const { data, error } = await api.POST('/companies', { body: { name } })
      if (error) throw new ProblemError(error)
      return data
    },
    onSuccess: (created) => {
      pick({ id: created.id, name: created.name })
      return queryClient.invalidateQueries({ queryKey: ['companies'] })
    },
  })

  return (
    <Combobox
      label="Company"
      name="company_id"
      options={(companies.data ?? []).map(({ id, name }) => ({ item: { id, name } }))}
      picked={picked}
      onPick={pick}
      optional={optional}
      add={{ label: 'Add new company', onAdd: create.mutate, isPending: create.isPending }}
    >
      {companies.error && <span className="text-red-600">Could not load companies: {companies.error.message}</span>}
      {create.error && <span className="text-red-600">Could not add the company: {create.error.message}</span>}
      {error && <span className="text-red-600">{error}</span>}
    </Combobox>
  )
}

export default CompanyField
