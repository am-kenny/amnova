import { useMutation, useQueryClient } from '@tanstack/react-query'
import { LogOut } from 'lucide-react'
import { api, ProblemError } from '../api/client.ts'
import { setLoggedIn } from './session.ts'

function LogoutButton() {
  const queryClient = useQueryClient()
  const mutation = useMutation({
    mutationFn: async () => {
      const { error } = await api.POST('/auth/logout')
      if (error) throw new ProblemError(error)
    },
    onSuccess: () => {
      setLoggedIn(false)
      // Drop the loaded data
      queryClient.clear()
    },
  })

  return (
    <div className="flex items-center gap-2">
      {mutation.error && <span className="text-sm text-red-600">{mutation.error.message}</span>}
      <button
        type="button"
        onClick={() => mutation.mutate()}
        disabled={mutation.isPending}
        title="Log out"
        className="rounded p-1 hover:bg-gray-100 disabled:opacity-50"
      >
        <LogOut className="size-5" />
      </button>
    </div>
  )
}

export default LogoutButton
