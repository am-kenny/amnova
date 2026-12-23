import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, ProblemError } from '../api/client.ts'
import type { components } from '../api/schema'

type Person = components['schemas']['Person']
type PersonInput = components['schemas']['PersonInput']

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

// useSavePerson adds a person, or replaces every field of the person with the id, and reloads the list.
export function useSavePerson(id?: number) {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (input: PersonInput) => {
      const { data, error } =
        id === undefined
          ? await api.POST('/people', { body: input })
          : await api.PUT('/people/{id}', { params: { path: { id } }, body: input })
      if (error) throw new ProblemError(error)
      return data
    },

    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['people'] }),
  })
}

// useDeletePerson deletes a person and removes them from the cached list.
export function useDeletePerson() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (id: number) => {
      const { error } = await api.DELETE('/people/{id}', { params: { path: { id } } })
      if (error) throw new ProblemError(error)
    },
    onSuccess: (_, id) => {
      queryClient.setQueryData<Person[]>(['people'], (people) => people?.filter((p) => p.id !== id))
    },
  })
}
