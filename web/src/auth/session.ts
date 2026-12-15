import { useSyncExternalStore } from 'react'
import { api } from '../api/client.ts'

let loggedIn = true
const listeners = new Set<() => void>()

api.use({
  onResponse({ response }) {
    if (response.status === 401) setLoggedIn(false)
  },
})

// setLoggedIn switches between the login screen and the app.
export function setLoggedIn(value: boolean) {
  if (value === loggedIn) return
  loggedIn = value
  for (const listener of listeners) listener()
}

function subscribe(listener: () => void) {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

// useLoggedIn turns false once the API answers 401 and true again after a successful login.
export function useLoggedIn(): boolean {
  return useSyncExternalStore(subscribe, () => loggedIn)
}
