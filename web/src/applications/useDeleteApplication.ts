import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api, ProblemError } from '../api/client.ts'
import type { components } from '../api/schema'

type Application = components['schemas']['Application']

// useDeleteApplication deletes an application and removes it from the cached list.
export function useDeleteApplication() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (id: number) => {
      const { error } = await api.DELETE('/applications/{id}', { params: { path: { id } } })
      if (error) throw new ProblemError(error)
    },
    onSuccess: (_, id) => {
      queryClient.setQueryData<Application[]>(['applications'], (apps) => apps?.filter((app) => app.id !== id))
    },
  })
}
