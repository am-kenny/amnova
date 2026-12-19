import { api } from '../api/client.ts'
import { router } from '../router.ts'

api.use({
  onResponse({ response }) {
    if (response.status !== 401) return

    const { pathname, href } = router.state.location
    if (pathname === '/login') return

    void router.navigate({ to: '/login', search: { redirect: href } })
  },
})
