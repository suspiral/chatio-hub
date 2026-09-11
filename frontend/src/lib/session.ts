import { useSyncExternalStore } from 'react'

const key = 'chatio.admin.token'
let preview = false
const listeners = new Set<() => void>()
export function getToken() {
  return sessionStorage.getItem(key) ?? ''
}
export function endSession() {
  sessionStorage.removeItem(key)
  preview = false
  listeners.forEach((listener) => listener())
}
export function startSession(token: string) {
  sessionStorage.setItem(key, token)
  preview = false
  listeners.forEach((listener) => listener())
}
export function startPreview() {
  if (!import.meta.env.DEV) return
  preview = true
  listeners.forEach((listener) => listener())
}
export function useSession() {
  return useSyncExternalStore(
    (listener) => {
      listeners.add(listener)
      return () => {
        listeners.delete(listener)
      }
    },
    () => (getToken() ? 'authenticated' : preview ? 'preview' : 'anonymous')
  )
}
