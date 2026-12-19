import { createFileRoute } from '@tanstack/react-router'
import LoginForm from '../auth/LoginForm.tsx'

type LoginSearch = {
  // Page to open after logging in
  redirect?: string
}

export const Route = createFileRoute('/login')({
  validateSearch: (search: Record<string, unknown>): LoginSearch => ({
    redirect: isLocalPath(search.redirect) ? search.redirect : undefined,
  }),
  component: LoginPage,
})

// isLocalPath accepts only paths on this site
function isLocalPath(value: unknown): value is string {
  return typeof value === 'string' && value.startsWith('/') && !value.startsWith('//')
}

function LoginPage() {
  const { redirect } = Route.useSearch()
  return <LoginForm redirect={redirect ?? '/'} />
}
