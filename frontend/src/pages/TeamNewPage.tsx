import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { Field } from '@/components/Field'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'

export function TeamNewPage() {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const [name, setName] = useState('')
  const create = useMutation({
    mutationFn: () => api.createTeam(name),
    onSuccess: (team) => {
      qc.invalidateQueries({ queryKey: ['teams'] })
      navigate({ to: '/settings/teams/$id', params: { id: team.id } })
    },
  })

  return (
    <div>
      <SettingsBreadcrumb crumbs={[{ label: 'Teams', to: '/settings/teams' }, { label: 'New' }]} />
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
            <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="Platform" required />
          </Field>
          {create.error ? <p className="text-sm text-destructive">{create.error.message}</p> : null}
          <div className="flex gap-2">
            <Button type="button" variant="outline" onClick={() => navigate({ to: '/settings/teams' })}>
              Cancel
            </Button>
            <Button type="submit" disabled={create.isPending || !name.trim()}>
              Add
            </Button>
          </div>
        </form>
      </Card>
    </div>
  )
}
