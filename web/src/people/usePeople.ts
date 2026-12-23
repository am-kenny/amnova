import { useQuery } from '@tanstack/react-query'
import { api, ProblemError } from '../api/client.ts'

// usePeople loads all people, sorted by name.
export function usePeople() {
  return useQuery({
    queryKey: ['people'],
    queryFn: async () => {
      const { data, error } = await api.GET('/people')
      if (error) throw new ProblemError(error)
      return data
    },
  })
}
