import createClient from 'openapi-fetch'
import type { components, paths } from './schema'

type Problem = components['schemas']['Problem']

// api calls the Go server. In development, Vite proxies /api to it.
export const api = createClient<paths>({ baseUrl: '/api/v1' })

// ProblemError carries an API problem response.
export class ProblemError extends Error {
  problem: Problem

  constructor(problem: Problem) {
    super(problem.title)
    this.problem = problem
  }
}
