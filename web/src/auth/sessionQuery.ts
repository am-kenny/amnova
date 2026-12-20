import { queryOptions } from '@tanstack/react-query'
import { api } from '../api/client.ts'

// sessionQuery remembers a logged-in session.
// It is fetched once and then set by login, logout and any 401.
export const sessionQuery = queryOptions({
  queryKey: ['session'],
  queryFn: async () => {
    const { response } = await api.GET('/auth/session')
    // Only a 401 means logged out; other failures let the page show its own error
    return response.status !== 401
  },
  staleTime: 'static',
  retry: false,
})
