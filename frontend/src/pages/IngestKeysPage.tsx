import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Pencil, Plus, ShieldOff } from 'lucide-react'
import { CardList, ListRow } from '@/components/CardList'
import { ActionsMenu, PageToolbar } from '@/components/PageToolbar'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { api, type IngestKey } from '@/lib/api'

export function IngestKeysPage() {
  const navigate = useNavigate()
  const keys = useQuery({ queryKey: ['ingest-keys'], queryFn: api.ingestKeys })

  return (
    <>
      <SettingsBreadcrumb crumbs={[{ label: 'Ingest keys' }]} />
      <PageToolbar
        title="Ingest keys"
        description="Organisation DSNs. Paste into a Sentry SDK. Routing to projects is by rules; unmatched events land on the default project, or stay unassigned if none is set."
        actions={
          <DropdownMenuItem onSelect={() => navigate({ to: '/settings/ingest/new' })}>
            <Plus />
            Add key
          </DropdownMenuItem>
        }
      />
      <CardList
        rows={keys.data}
        loading={keys.isLoading}
        error={keys.error}
        empty="No ingest keys."
        rowKey={(k) => k.id}
        render={(k) => <KeyRow keyRow={k} last={(keys.data?.length ?? 0) <= 1} />}
      />
    </>
  )
}

function reachLabel(reach: IngestKey['reach']) {
  switch (reach) {
    case 'internal':
      return 'Internal'
    case 'both':
      return 'Both'
    default:
      return 'External'
  }
}

function KeyRow({ keyRow, last }: { keyRow: IngestKey; last: boolean }) {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const archive = useMutation({
    mutationFn: () => api.archiveIngestKey(keyRow.id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['ingest-keys'] }),
  })

  function open() {
    navigate({ to: '/settings/ingest/$id', params: { id: keyRow.id } })
  }

  const pub =
    keyRow.public_key.length > 12 ? `${keyRow.public_key.slice(0, 8)}…` : keyRow.public_key

  return (
    <ListRow
      label={keyRow.name}
      onOpen={open}
      actions={
        <ActionsMenu icon label={`${keyRow.name} actions`}>
          <DropdownMenuItem onSelect={open}>
            <Pencil />
            Edit
          </DropdownMenuItem>
          <DropdownMenuItem
            variant="destructive"
            disabled={archive.isPending || last}
            onSelect={() => {
              if (confirm(`Revoke ${keyRow.name}? SDKs using this DSN will stop ingesting.`)) archive.mutate()
            }}
          >
            <ShieldOff />
            Revoke
          </DropdownMenuItem>
        </ActionsMenu>
      }
    >
      <span className="min-w-0 flex-1">
        <span className="block truncate text-sm font-medium">{keyRow.name}</span>
        <span className="block truncate font-mono text-xs text-muted-foreground">
          /{keyRow.dsn_id} · {pub} · {reachLabel(keyRow.reach)}
        </span>
      </span>
    </ListRow>
  )
}
