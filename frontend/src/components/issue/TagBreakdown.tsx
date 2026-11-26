import type { TagGroup } from '@/lib/api'

export function TagBreakdown({ tags }: { tags: TagGroup[] }) {
  if (!tags.length) {
    return <p className="text-sm text-muted-foreground">No tags on retained events yet.</p>
  }
  return (
    <div className="grid gap-6">
      {tags.map((g) => (
        <section key={g.key}>
          <h2 className="mb-2 text-sm font-medium">{g.key}</h2>
          <ValueBars values={g.values} total={g.total} />
        </section>
      ))}
    </div>
  )
}

export function ValueBars({
  values,
  total,
}: {
  values: TagGroup['values']
  total: number
}) {
  return (
    <ul className="grid gap-1.5">
      {values.map((v) => {
        const pct = total ? Math.round((v.count / total) * 100) : 0
        return (
          <li key={v.value} className="grid grid-cols-[minmax(0,1fr)_4.5rem] items-center gap-3 text-sm">
            <div>
              <div className="flex justify-between gap-2">
                <span className="truncate font-mono text-xs">{v.value}</span>
                <span className="shrink-0 text-xs text-muted-foreground">
                  {v.count} · {pct}%
                </span>
              </div>
              <div className="mt-1 h-1.5 overflow-hidden rounded-full bg-muted">
                <div className="h-full rounded-full bg-primary" style={{ width: `${pct}%` }} />
              </div>
            </div>
          </li>
        )
      })}
    </ul>
  )
}
