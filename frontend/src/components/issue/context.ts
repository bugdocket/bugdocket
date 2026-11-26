import type { ContextGroup } from '@/lib/api'

export const contextPreview = 8

export function contextCount(distinct: number, total: number) {
  return `${distinct} distinct / ${total} total`
}

export function contextSummary(key: string, n: number) {
  const stem = key.endsWith('_id') ? key.slice(0, -3) : key
  const word = n === 1 ? stem : `${stem}s`
  return `${n} ${word}`
}

export function contextCsv(group: Pick<ContextGroup, 'values' | 'total'>) {
  const lines = ['value,count,percent']
  for (const v of group.values) {
    const pct = group.total ? Math.round((v.count / group.total) * 100) : 0
    lines.push(`${csvCell(v.value)},${v.count},${pct}`)
  }
  return lines.join('\n')
}

function csvCell(value: string) {
  if (/[",\n]/.test(value)) return `"${value.replaceAll('"', '""')}"`
  return value
}

export function downloadContextCsv(issueId: string, group: ContextGroup) {
  const blob = new Blob([contextCsv(group)], { type: 'text/csv' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${issueId}-${group.key}.csv`
  a.click()
  URL.revokeObjectURL(url)
}
