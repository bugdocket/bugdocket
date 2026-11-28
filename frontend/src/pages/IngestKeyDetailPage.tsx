import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { ShieldOff } from 'lucide-react'
import { useState } from 'react'
import { ActionsMenu } from '@/components/PageToolbar'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { api } from '@/lib/api'

export function IngestKeyDetailPage({ id }: { id: string }) {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const keys = useQuery({ queryKey: ['ingest-keys'], queryFn: api.ingestKeys })
  const keyQ = useQuery({ queryKey: ['ingest-key', id], queryFn: () => api.ingestKey(id) })
  const key = keyQ.data
  const [copied, setCopied] = useState(false)

  const archive = useMutation({
    mutationFn: () => api.archiveIngestKey(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['ingest-keys'] })
      navigate({ to: '/settings/ingest' })
    },
  })

  if (keyQ.isLoading) return <p className="text-sm text-muted-foreground">Loading…</p>
  if (!key) return <p className="text-sm text-destructive">Ingest key not found.</p>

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
      <Card className="grid max-w-xl gap-3">
        <code className="break-all rounded-md bg-muted px-2 py-1 font-mono text-xs">{key.dsn}</code>
        <Button
          size="sm"
          variant="outline"
          className="w-fit"
          onClick={async () => {
            await navigator.clipboard.writeText(key.dsn)
            setCopied(true)
          }}
        >
          {copied ? 'Copied' : 'Copy DSN'}
        </Button>
        <pre className="overflow-auto rounded-md bg-muted p-3 font-mono text-xs">{snippet(key.dsn)}</pre>
        {archive.error ? <p className="text-sm text-destructive">{archive.error.message}</p> : null}
      </Card>
    </div>
  )
}

function snippet(dsn: string) {
  return `import sentry_sdk
sentry_sdk.init(dsn="${dsn}")`
}
