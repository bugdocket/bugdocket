import { isNotFound } from '@/lib/errors'

export function detailStatus(
  query: { isLoading: boolean; isError: boolean; error: unknown; data: unknown },
  missing: string,
  failed: string,
) {
  if (query.isLoading) return { kind: 'loading' as const, text: 'Loading…' }
  if (query.isError) {
    if (isNotFound(query.error)) return { kind: 'missing' as const, text: missing }
    const extra = query.error instanceof Error && query.error.message.trim() ? ` ${query.error.message}` : ''
    return { kind: 'error' as const, text: `${failed}${extra}` }
  }
  if (!query.data) return { kind: 'missing' as const, text: missing }
  return { kind: 'ok' as const, text: '' }
}
