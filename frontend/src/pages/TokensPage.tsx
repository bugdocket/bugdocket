import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { AccountBreadcrumb } from '@/components/AccountBreadcrumb'
import { DataTable } from '@/components/DataTable'
import { Field } from '@/components/Field'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { api, type CreatedAPIToken } from '@/lib/api'
import { formatWhen } from '@/lib/time'

export function TokensPage() {
  const qc = useQueryClient()
  const tokens = useQuery({ queryKey: ['api-tokens'], queryFn: api.tokens })
  const [createOpen, setCreateOpen] = useState(false)
  const [created, setCreated] = useState<CreatedAPIToken | null>(null)

  const revoke = useMutation({
    mutationFn: (id: string) => api.revokeToken(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['api-tokens'] }),
  })

  return (
    <>
      <AccountBreadcrumb crumbs={[{ label: 'API tokens' }]} />
      <div className="mb-4">
        <h1 className="text-xl font-semibold tracking-tight">API tokens</h1>
        <p className="mt-1 text-sm text-muted-foreground">Personal tokens for scripts and the HTTP API.</p>
      </div>
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <p className="text-sm text-muted-foreground">
          For scripts and MCP servers. The secret is shown once. Send it as a Bearer token.
        </p>
        <Button
          type="button"
          size="sm"
          className="shrink-0"
          onClick={() => {
            setCreated(null)
            setCreateOpen(true)
          }}
        >
          Create token
        </Button>
      </div>
      <DataTable
        rows={tokens.data}
        loading={tokens.isLoading}
        error={tokens.error}
        empty="No API tokens yet."
        rowKey={(t) => t.id}
        columns={[
          { header: 'Name', cell: (t) => t.name },
          { header: 'Prefix', className: 'font-mono text-xs', cell: (t) => t.token_prefix },
          {
            header: 'Created',
            className: 'text-muted-foreground',
            cell: (t) => formatWhen(t.created_at),
          },
          {
            header: 'Last used',
            className: 'text-muted-foreground',
            cell: (t) => (t.last_used_at ? formatWhen(t.last_used_at) : 'Never'),
          },
          {
            header: '',
            cell: (t) => (
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={revoke.isPending}
                onClick={() => {
                  if (confirm(`Revoke ${t.name}? Anything using this token will stop working.`)) revoke.mutate(t.id)
                }}
              >
                Revoke
              </Button>
            ),
          },
        ]}
      />
      {revoke.error ? <p className="mt-3 text-sm text-destructive">{revoke.error.message}</p> : null}
      <CreateTokenDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        created={created}
        onCreated={setCreated}
      />
    </>
  )
}

function CreateTokenDialog({
  open,
  onOpenChange,
  created,
  onCreated,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  created: CreatedAPIToken | null
  onCreated: (token: CreatedAPIToken) => void
}) {
  const qc = useQueryClient()
  const [name, setName] = useState('')
  const [password, setPassword] = useState('')
  const [copied, setCopied] = useState(false)
  const create = useMutation({
    mutationFn: () => api.createToken(name, password),
    onSuccess: (t) => {
      setName('')
      setPassword('')
      setCopied(false)
      onCreated(t)
      qc.invalidateQueries({ queryKey: ['api-tokens'] })
    },
  })

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        {created ? (
          <div className="grid gap-3">
            <DialogHeader>
              <DialogTitle>Copy your token</DialogTitle>
            </DialogHeader>
            <p className="text-sm text-muted-foreground">This is the only time the secret is shown.</p>
            <code className="break-all rounded-md bg-muted px-2 py-1 font-mono text-xs">{created.token}</code>
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                Done
              </Button>
              <Button
                type="button"
                onClick={async () => {
                  await navigator.clipboard.writeText(created.token)
                  setCopied(true)
                }}
              >
                {copied ? 'Copied' : 'Copy'}
              </Button>
            </DialogFooter>
          </div>
        ) : (
          <form
            className="grid gap-3"
            onSubmit={(e) => {
              e.preventDefault()
              create.mutate()
            }}
          >
            <DialogHeader>
              <DialogTitle>Create API token</DialogTitle>
            </DialogHeader>
            <Field label="Name">
              <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="MCP" required />
            </Field>
            <Field label="Current password">
              <Input
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
                autoComplete="current-password"
              />
            </Field>
            {create.error ? <p className="text-sm text-destructive">{create.error.message}</p> : null}
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                Cancel
              </Button>
              <Button type="submit" disabled={create.isPending}>
                {create.isPending ? 'Creating…' : 'Create'}
              </Button>
            </DialogFooter>
          </form>
        )}
      </DialogContent>
    </Dialog>
  )
}
