import { createFileRoute, Link, Outlet } from '@tanstack/react-router'
import LogoutButton from '../auth/LogoutButton.tsx'

export const Route = createFileRoute('/_app')({
  component: AppLayout,
})

function AppLayout() {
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
