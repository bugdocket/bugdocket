import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Pencil, Plus, ShieldOff } from 'lucide-react'
import { useState } from 'react'
import { CardList, ListRow } from '@/components/CardList'
import { Field } from '@/components/Field'
import { ActionsMenu, PageToolbar } from '@/components/PageToolbar'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { api, type IngestKey } from '@/lib/api'

export function IngestKeysPage() {
  const keys = useQuery({ queryKey: ['ingest-keys'], queryFn: api.ingestKeys })
  const [addOpen, setAddOpen] = useState(false)

  return (
    <>
      <SettingsBreadcrumb crumbs={[{ label: 'Ingest keys' }]} />
      <PageToolbar
        title="Ingest keys"
        description="Organisation DSNs. Paste into a Sentry SDK. Routing to projects is by rules; unmatched events land on the default project, or stay unassigned if none is set."
        actions={
          <DropdownMenuItem onSelect={() => setAddOpen(true)}>
            <Plus />
            Add key
          </DropdownMenuItem>
        }
      />
      <CardList
        rows={keys.data}
        loading={keys.isLoading}
        empty="No ingest keys."
        rowKey={(k) => k.id}
        render={(k) => <KeyRow keyRow={k} last={(keys.data?.length ?? 0) <= 1} />}
      />
      <AddKeyDialog open={addOpen} onOpenChange={setAddOpen} />
    </>
  )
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
          /{keyRow.dsn_id} · {pub}
        </span>
      </span>
    </ListRow>
  )
}

function AddKeyDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
  const qc = useQueryClient()
  const [name, setName] = useState('')
  const create = useMutation({
    mutationFn: () => api.createIngestKey(name),
    onSuccess: () => {
      setName('')
      qc.invalidateQueries({ queryKey: ['ingest-keys'] })
      onOpenChange(false)
    },
  })

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <form
          className="grid gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            create.mutate()
          }}
        >
          <DialogHeader>
            <DialogTitle>Add ingest key</DialogTitle>
          </DialogHeader>
          <Field label="Name">
            <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="Browser" required />
          </Field>
          {create.error ? <p className="text-sm text-destructive">{create.error.message}</p> : null}
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              Cancel
            </Button>
            <Button type="submit" disabled={create.isPending}>
              Add
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
