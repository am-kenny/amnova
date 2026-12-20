import type { QueryClient } from '@tanstack/react-query'
import { createRootRouteWithContext, Link, Outlet, redirect } from '@tanstack/react-router'
import { sessionQuery } from '../auth/sessionQuery.ts'

type RouterContext = {
  queryClient: QueryClient
}

export const Route = createRootRouteWithContext<RouterContext>()({
  // Every page except /login needs a session
  beforeLoad: async ({ context, location }) => {
    if (location.pathname === '/login') return

    const loggedIn = await context.queryClient.query(sessionQuery)
    if (!loggedIn) throw redirect({ to: '/login', search: { redirect: location.href } })
  },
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
