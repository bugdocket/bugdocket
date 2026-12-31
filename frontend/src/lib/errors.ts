export function errorMessage(err: unknown, fallback: string) {
  if (err instanceof Error && err.message.trim()) return err.message
  return fallback
}

export function isNotFound(err: unknown) {
  return err instanceof Error && err.message === 'not found'
}

export const PROJECT_KEY_RE = /^[A-Z][A-Z0-9]{1,5}$/
export const PROJECT_KEY_MESSAGE =
  'Key must be 2–6 characters, starting with A–Z, then A–Z or 0–9. Example: APP.'

export function passwordError(password: string) {
  if (password.length < 10) return 'Password must be at least 10 characters.'
  if (password.length > 72) return 'Password must be at most 72 characters.'
  return ''
}
