import { createFileRoute, redirect } from '@tanstack/react-router'
import { api } from '../api/client.ts'
import LoginForm from '../auth/LoginForm.tsx'

type LoginSearch = {
  // Page to open after logging in
  redirect?: string
}

export const Route = createFileRoute('/login')({
  validateSearch: (search: Record<string, unknown>): LoginSearch => ({
    redirect: isLocalPath(search.redirect) ? search.redirect : undefined,
  }),
  // Redirect if already logged in
  beforeLoad: async ({ search }) => {
    const { response } = await api.GET('/auth/session')
    if (response.ok) throw redirect({ href: search.redirect ?? '/' })
  },
  component: LoginPage,
})

// isLocalPath accepts only paths on this site
function isLocalPath(value: unknown): value is string {
  return typeof value === 'string' && value.startsWith('/') && !value.startsWith('//')
}

function LoginPage() {
  const search = Route.useSearch()
  return <LoginForm redirect={search.redirect ?? '/'} />
}
