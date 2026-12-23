import { createFileRoute, Link, Outlet } from '@tanstack/react-router'
import LogoutButton from '../auth/LogoutButton.tsx'

export const Route = createFileRoute('/_app')({
  component: AppLayout,
})

function AppLayout() {
  return (
    <main className="mx-auto max-w-5xl p-6">
      <header className="mb-6 flex items-center gap-6">
        <h1 className="text-3xl font-semibold">
          <Link to="/">AmNova</Link>
        </h1>
        <nav className="flex gap-4">
          <Link to="/" activeOptions={{ exact: true }} activeProps={{ className: 'font-semibold' }}>
            Applications
          </Link>
          <Link to="/people" activeProps={{ className: 'font-semibold' }}>
            People
          </Link>
        </nav>
        <div className="ml-auto">
          <LogoutButton />
        </div>
      </header>
      <Outlet />
    </main>
  )
}
