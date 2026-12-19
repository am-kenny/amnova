import { createRootRoute, Link, Outlet } from '@tanstack/react-router'

export const Route = createRootRoute({
  component: Outlet,
  notFoundComponent: NotFound,
})

function NotFound() {
  return (
    <main className="mx-auto flex max-w-5xl flex-col items-start gap-3 p-6 pt-24">
      <h1 className="text-xl font-semibold">Page not found</h1>
      <p className="text-gray-600">There is nothing at this address.</p>
      <Link to="/" className="rounded bg-black px-4 py-1 text-white">
        Back to applications
      </Link>
    </main>
  )
}
