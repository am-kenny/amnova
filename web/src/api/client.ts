import createClient from 'openapi-fetch'
import type { paths } from './schema'

// api calls the Go server. In development, Vite proxies /api to it.
export const api = createClient<paths>({ baseUrl: '/api/v1' })
