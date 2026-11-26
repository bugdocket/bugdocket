import { useEffect, useState } from 'react'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { ValueBars } from '@/components/issue/TagBreakdown'
import { contextCount, contextPreview, downloadContextCsv } from '@/components/issue/context'
import type { ContextGroup } from '@/lib/api'

export function ContextBreakdown({
  issueId,
  context,
  focusKey,
}: {
  issueId: string
  context: ContextGroup[]
  focusKey?: string
}) {
  const [openKey, setOpenKey] = useState<string | null>(null)
  const open = context.find((g) => g.key === openKey) ?? null

  useEffect(() => {
    if (!focusKey) return
    document.getElementById(`context-${focusKey}`)?.scrollIntoView({ block: 'nearest' })
  }, [focusKey])

  if (!context.length) {
    return null
  }

  return (
    <div className="grid gap-6">
      <h2 className="text-sm font-medium">Context</h2>
      {context.map((g) => (
        <section
          key={g.key}
          id={`context-${g.key}`}
          className={focusKey === g.key ? 'rounded-md bg-muted p-2' : undefined}
        >
          {g.kind === 'constant' ? (
            <div className="grid grid-cols-[9rem_minmax(0,1fr)] gap-2 text-sm">
              <span className="text-muted-foreground">{g.key}</span>
              <span className="break-all font-mono text-xs">{g.values[0]?.value}</span>
            </div>
          ) : g.kind === 'unique' ? (
            <div className="flex items-baseline justify-between gap-3 text-sm">
              <span>{g.key}</span>
              <Button variant="ghost" size="sm" onClick={() => setOpenKey(g.key)}>
                {contextCount(g.distinct, g.total)}
              </Button>
            </div>
          ) : (
            <div>
              <div className="mb-2 flex items-baseline justify-between gap-3">
                <h3 className="text-sm font-medium">{g.key}</h3>
                <span className="text-xs text-muted-foreground">{contextCount(g.distinct, g.total)}</span>
              </div>
              <ValueBars values={g.values.slice(0, contextPreview)} total={g.total} />
              {g.values.length > contextPreview ? (
                <Button className="mt-2" variant="ghost" size="sm" onClick={() => setOpenKey(g.key)}>
                  {g.values.length - contextPreview} more
                </Button>
              ) : null}
            </div>
          )}
        </section>
      ))}
      <Dialog open={open != null} onOpenChange={(next) => !next && setOpenKey(null)}>
        <DialogContent className="max-w-lg">
          {open ? (
            <>
              <DialogHeader>
                <DialogTitle>{open.key}</DialogTitle>
                <DialogDescription>{contextCount(open.distinct, open.total)}</DialogDescription>
              </DialogHeader>
              <div className="max-h-80 overflow-auto">
                <table className="w-full text-sm">
                  <thead className="sticky top-0 bg-popover text-left text-xs text-muted-foreground">
                    <tr>
                      <th className="py-1 pr-3 font-medium">Value</th>
                      <th className="py-1 pr-3 text-right font-medium">Count</th>
                      <th className="py-1 text-right font-medium">Percent</th>
                    </tr>
                  </thead>
                  <tbody>
                    {open.values.map((v) => {
                      const pct = open.total ? Math.round((v.count / open.total) * 100) : 0
                      return (
                        <tr key={v.value} className="border-t border-border">
                          <td className="break-all py-1.5 pr-3 font-mono text-xs">{v.value}</td>
                          <td className="py-1.5 pr-3 text-right tabular-nums">{v.count}</td>
                          <td className="py-1.5 text-right tabular-nums">{pct}%</td>
                        </tr>
                      )
                    })}
                  </tbody>
                </table>
              </div>
              <DialogFooter>
                <Button variant="outline" onClick={() => downloadContextCsv(issueId, open)}>
                  Download CSV
                </Button>
              </DialogFooter>
            </>
          ) : null}
        </DialogContent>
      </Dialog>
    </div>
  )
}
