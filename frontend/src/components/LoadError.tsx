import { errorMessage } from '@/lib/errors'

export function LoadError({
  error,
  fallback,
}: {
  error: unknown
  fallback: string
}) {
  return <p className="text-sm text-destructive">{errorMessage(error, fallback)}</p>
}

export function ListErrorBanner({ error }: { error: unknown }) {
  if (!error) return null
  return (
    <p className="mb-3 text-sm text-destructive" role="alert">
      {errorMessage(error, 'Could not load this list. Try again.')}
    </p>
  )
}
