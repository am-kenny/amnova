import { useQuery } from '@tanstack/react-query'
import { api, ProblemError } from '../api/client.ts'

// useCompanies loads all companies, sorted by name.
export function useCompanies() {
  return useQuery({
    queryKey: ['companies'],
    queryFn: async () => {
      const { data, error } = await api.GET('/companies')
      if (error) throw new ProblemError(error)
      return data
    },
  })
}
