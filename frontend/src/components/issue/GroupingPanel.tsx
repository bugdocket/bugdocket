import { Card } from '@/components/ui/card'
import type { GroupingInfo } from '@/lib/api'

export function GroupingPanel({ grouping }: { grouping: GroupingInfo }) {
  return (
    <div className="grid gap-4">
      <p className="text-sm text-muted-foreground">{grouping.algorithm}</p>
      <Card className="grid gap-3">
        <Row k="Exception type" v={grouping.exception_type || '—'} />
        <Row k="Culprit" v={grouping.culprit || '—'} />
        <Row k="Message" v={grouping.message || '—'} />
        <Row k="Normalised" v={grouping.normalised_message || '—'} />
        <div>
          <p className="text-xs font-medium text-muted-foreground">Fingerprint</p>
          <p className="mt-1 break-all font-mono text-xs">{grouping.fingerprint}</p>
        </div>
      </Card>
    </div>
  )
}

function Row({ k, v }: { k: string; v: string }) {
  return (
    <div>
      <p className="text-xs font-medium text-muted-foreground">{k}</p>
      <p className="mt-1 break-all font-mono text-sm">{v}</p>
    </div>
  )
}
