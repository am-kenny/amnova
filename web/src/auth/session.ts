import { api } from '../api/client.ts'
import { router } from '../router.ts'

api.use({
  onResponse({ request, response }) {
    if (response.status !== 401) return

    // These answer 401 while logging in, not because a session ended
    const { pathname: apiPath } = new URL(request.url)
    if (apiPath.endsWith('/auth/login') || apiPath.endsWith('/auth/session')) return

    const { pathname, href } = router.state.location
    if (pathname === '/login') return

    void router.navigate({ to: '/login', search: { redirect: href } })
  },
})
