import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { Field } from '@/components/Field'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'

export function IngestKeyNewPage() {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const [name, setName] = useState('')
  const create = useMutation({
    mutationFn: () => api.createIngestKey(name),
    onSuccess: (key) => {
      qc.invalidateQueries({ queryKey: ['ingest-keys'] })
      navigate({ to: '/settings/ingest/$id', params: { id: key.id } })
    },
  })

  return (
    <div>
      <SettingsBreadcrumb crumbs={[{ label: 'Ingest keys', to: '/settings/ingest' }, { label: 'New' }]} />
      <h1 className="mb-6 text-xl font-semibold tracking-tight">New</h1>
      <Card>
        <form
          className="grid gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            create.mutate()
          }}
        >
          <Field label="Name">
            <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="Browser" required />
          </Field>
          {create.error ? <p className="text-sm text-destructive">{create.error.message}</p> : null}
          <div className="flex gap-2">
            <Button type="button" variant="outline" onClick={() => navigate({ to: '/settings/ingest' })}>
              Cancel
            </Button>
            <Button type="submit" disabled={create.isPending}>
              Add
            </Button>
          </div>
        </form>
      </Card>
    </div>
  )
}
