import { createRootRoute, Link, Outlet } from '@tanstack/react-router'
import LoginForm from '../auth/LoginForm.tsx'
import LogoutButton from '../auth/LogoutButton.tsx'
import { useLoggedIn } from '../auth/session.ts'

export const Route = createRootRoute({
  component: Layout,
  notFoundComponent: NotFound,
})

function Layout() {
  const loggedIn = useLoggedIn()
  if (!loggedIn) return <LoginForm />

  return (
    <main className="mx-auto max-w-5xl p-6">
      <header className="mb-6 flex items-center justify-between">
        <h1 className="text-3xl font-semibold">
          <Link to="/">AmNova</Link>
        </h1>
        <LogoutButton />
      </header>
      <Outlet />
    </main>
  )
}

function NotFound() {
  return (
    <section className="flex flex-col items-start gap-3 py-12">
      <h2 className="text-xl font-semibold">Page not found</h2>
      <p className="text-gray-600">There is nothing at this address.</p>
      <Link to="/" className="rounded bg-black px-4 py-1 text-white">
        Back to applications
      </Link>
    </section>
  )
}
