import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { ShieldOff } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Field, SelectBox } from '@/components/Field'
import { ActionsMenu } from '@/components/PageToolbar'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { api, type IngestKey } from '@/lib/api'
import { detailStatus } from '@/lib/detail'

const reaches: { value: IngestKey['reach']; label: string }[] = [
  { value: 'external', label: 'External' },
  { value: 'internal', label: 'Internal' },
  { value: 'both', label: 'Both' },
]

export function IngestKeyDetailPage({ id }: { id: string }) {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const keys = useQuery({ queryKey: ['ingest-keys'], queryFn: api.ingestKeys })
  const keyQ = useQuery({ queryKey: ['ingest-key', id], queryFn: () => api.ingestKey(id) })
  const key = keyQ.data
  const [reach, setReach] = useState<IngestKey['reach']>('external')

  useEffect(() => {
    if (!key) return
    setReach(key.reach)
  }, [key])

  const archive = useMutation({
    mutationFn: () => api.archiveIngestKey(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['ingest-keys'] })
      navigate({ to: '/settings/ingest' })
    },
  })
  const saveReach = useMutation({
    mutationFn: (next: IngestKey['reach']) => api.updateIngestKeyReach(id, next),
    onSuccess: (updated) => {
      qc.setQueryData(['ingest-key', id], updated)
      qc.invalidateQueries({ queryKey: ['ingest-keys'] })
      navigate({ to: '/settings/ingest' })
    },
  })

  function save() {
    if (!key) return
    if (reach !== key.reach && !confirm(reachChangeMessage(key, reach))) return
    saveReach.mutate(reach)
  }

  const status = detailStatus(keyQ, 'Ingest key not found.', 'Could not load this ingest key.')
  if (status.kind === 'loading') return <p className="text-sm text-muted-foreground">{status.text}</p>
  if (status.kind !== 'ok' || !key) return <p className="text-sm text-destructive">{status.text}</p>

  const lines = dsnLines(key)
  const needsInternal = key.reach === 'internal' || key.reach === 'both'

  return (
    <div>
      <SettingsBreadcrumb crumbs={[{ label: 'Ingest keys', to: '/settings/ingest' }, { label: key.name }]} />
      <div className="mb-6 flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight">{key.name}</h1>
          <p className="font-mono text-xs text-muted-foreground">/{key.dsn_id}</p>
        </div>
        <ActionsMenu>
          <DropdownMenuItem
            variant="destructive"
            disabled={archive.isPending || (keys.data?.length ?? 0) <= 1}
            onSelect={() => {
              if (confirm(`Revoke ${key.name}? SDKs using this DSN will stop ingesting.`)) archive.mutate()
            }}
          >
            <ShieldOff />
            Revoke
          </DropdownMenuItem>
        </ActionsMenu>
      </div>
      <Card className="grid gap-3">
        <Field label="Reach">
          <SelectBox
            aria-label="Reach"
            value={reach}
            disabled={saveReach.isPending}
            onValueChange={(value) => setReach(value as IngestKey['reach'])}
            options={reaches}
          />
        </Field>
        <p className="text-sm text-muted-foreground">
          External is the public listener. Internal is the private ingest listener. Both accepts either.
        </p>
        {lines.map((line) => (
          <DSNBlock key={line.label} label={line.label} dsn={line.dsn} />
        ))}
        {needsInternal && !key.internal_dsn ? (
          <p className="text-sm text-muted-foreground">Set INGEST_URL on the server to copy the internal DSN.</p>
        ) : null}
        {saveReach.error ? <p className="text-sm text-destructive">{saveReach.error.message}</p> : null}
        {archive.error ? <p className="text-sm text-destructive">{archive.error.message}</p> : null}
        <div className="flex gap-2">
          <Button type="button" variant="outline" onClick={() => navigate({ to: '/settings/ingest' })}>
            Cancel
          </Button>
          <Button onClick={save} disabled={saveReach.isPending}>
            {saveReach.isPending ? 'Saving…' : 'Save'}
          </Button>
        </div>
      </Card>
    </div>
  )
}

function reachChangeMessage(key: IngestKey, reach: IngestKey['reach']) {
  const label = reaches.find((item) => item.value === reach)?.label ?? reach
  if (reach === 'internal' && !key.internal_dsn) {
    return `Change ${key.name} to ${label}? This key will accept no events until INGEST_URL is set.`
  }
  if (reach === 'external') {
    return `Change ${key.name} to ${label}? The private listener will reject this key.`
  }
  if (reach === 'internal') {
    return `Change ${key.name} to ${label}? The public listener will reject this key.`
  }
  if (!key.internal_dsn) {
    return `Change ${key.name} to ${label}? The public listener still accepts this key. Set INGEST_URL to copy the internal DSN.`
  }
  return `Change ${key.name} to ${label}? This key will be accepted on the public and private listeners.`
}

function dsnLines(key: IngestKey) {
  const lines: { label: string; dsn: string }[] = []
  if (key.dsn) lines.push({ label: key.reach === 'both' ? 'Public DSN' : 'DSN', dsn: key.dsn })
  if (key.internal_dsn) lines.push({ label: key.reach === 'both' ? 'Internal DSN' : 'DSN', dsn: key.internal_dsn })
  return lines
}

function DSNBlock({ label, dsn }: { label: string; dsn: string }) {
  const [copied, setCopied] = useState(false)
  return (
    <div className="grid gap-2">
      <p className="text-sm font-medium">{label}</p>
      <code className="break-all rounded-md bg-muted px-2 py-1 font-mono text-xs">{dsn}</code>
      <Button
        size="sm"
        variant="outline"
        className="w-fit"
        onClick={async () => {
          await navigator.clipboard.writeText(dsn)
          setCopied(true)
        }}
      >
        {copied ? 'Copied' : 'Copy DSN'}
      </Button>
      <pre className="overflow-auto rounded-md bg-muted p-3 font-mono text-xs">{snippet(dsn)}</pre>
    </div>
  )
}

function snippet(dsn: string) {
  return `import sentry_sdk
sentry_sdk.init(dsn="${dsn}")`
}
