import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useRouter } from '@tanstack/react-router'
import type { SubmitEvent } from 'react'
import { api, ProblemError } from '../api/client.ts'
import { sessionQuery } from './sessionQuery.ts'

type LoginFormProps = {
  redirect: string
}

function LoginForm({ redirect }: LoginFormProps) {
  const router = useRouter()
  const queryClient = useQueryClient()
  const mutation = useMutation({
    mutationFn: async (password: string) => {
      const { error } = await api.POST('/auth/login', { body: { password } })
      if (error) throw new ProblemError(error)
    },
    onSuccess: () => {
      queryClient.setQueryData(sessionQuery.queryKey, true)
      router.history.push(redirect)
    },
  })

  function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    mutation.mutate(String(fields.get('password')))
  }

  return (
    <main className="mx-auto flex max-w-xs flex-col gap-6 p-6 pt-24">
      <h1 className="text-3xl font-semibold">AmNova</h1>
      <form onSubmit={handleSubmit} className="flex flex-col gap-3">
        {/* Password managers save a password together with a user name */}
        <input type="text" name="username" autoComplete="username" value="amnova" readOnly hidden />
        <label className="flex flex-col gap-1 text-sm">
          Password
          <input
            type="password"
            name="password"
            autoComplete="current-password"
            required
            autoFocus
            className="rounded border px-2 py-1"
          />
        </label>
        <button
          type="submit"
          disabled={mutation.isPending}
          className="rounded bg-black px-4 py-1 text-white disabled:opacity-50"
        >
          Log in
        </button>
        {mutation.error && <p className="text-sm text-red-600">{mutation.error.message}</p>}
      </form>
    </main>
  )
}

export default LoginForm
