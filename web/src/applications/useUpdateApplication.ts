import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api, ProblemError } from '../api/client.ts'
import type { components } from '../api/schema'

type Application = components['schemas']['Application']
type ApplicationUpdate = components['schemas']['ApplicationUpdate']

// useUpdateApplication changes one application and puts the result into the cached list.
export function useUpdateApplication(id: number) {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (update: ApplicationUpdate) => {
      const { data, error } = await api.PATCH('/applications/{id}', {
        params: { path: { id } },
        body: update,
      })
      if (error) throw new ProblemError(error)
      return data
    },
    onSuccess: (updated) => {
      queryClient.setQueryData<Application[]>(['applications'], (apps) =>
        apps?.map((app) => (app.id === updated.id ? updated : app)),
      )
    },
  })
}
