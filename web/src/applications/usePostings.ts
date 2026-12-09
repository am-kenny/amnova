import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api, ProblemError } from '../api/client.ts'
import type { components } from '../api/schema'

type Application = components['schemas']['Application']
type Posting = components['schemas']['Posting']

// useChangePostings returns a function that changes the cached postings of one application.
function useChangePostings(applicationId: number) {
  const queryClient = useQueryClient()

  return (change: (postings: Posting[]) => Posting[]) => {
    queryClient.setQueryData<Application[]>(['applications'], (apps) =>
      apps?.map((app) => (app.id === applicationId ? { ...app, postings: change(app.postings) } : app)),
    )
  }
}

// useCreatePosting adds a posting to an application and puts it into the cached list.
export function useCreatePosting(applicationId: number) {
  const changePostings = useChangePostings(applicationId)

  return useMutation({
    mutationFn: async (url: string) => {
      const { data, error } = await api.POST('/postings', {
        body: { application_id: applicationId, url },
      })
      if (error) throw new ProblemError(error)
      return data
    },
    onSuccess: (posting) => changePostings((postings) => [...postings, posting]),
  })
}

// useDeletePosting deletes a posting of an application and removes it from the cached list.
export function useDeletePosting(applicationId: number) {
  const changePostings = useChangePostings(applicationId)

  return useMutation({
    mutationFn: async (id: number) => {
      const { error } = await api.DELETE('/postings/{id}', { params: { path: { id } } })
      if (error) throw new ProblemError(error)
      return id
    },
    onSuccess: (id) => changePostings((postings) => postings.filter((posting) => posting.id !== id)),
  })
}
