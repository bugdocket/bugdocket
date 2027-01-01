import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Ban, CircleCheck } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Field, SelectBox } from '@/components/Field'
import { MultiSelect } from '@/components/MultiSelect'
import { ActionsMenu } from '@/components/PageToolbar'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { api, type User } from '@/lib/api'
import { detailStatus } from '@/lib/detail'

export function PersonDetailPage({ id }: { id: string }) {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const userQ = useQuery({ queryKey: ['user', id], queryFn: () => api.user(id) })
  const teams = useQuery({ queryKey: ['teams'], queryFn: api.teams })
  const user = userQ.data
  const [role, setRole] = useState<User['role']>('member')
  const [teamIDs, setTeamIDs] = useState<string[]>([])

  useEffect(() => {
    if (!user) return
    setRole(user.role)
    setTeamIDs(user.team_ids)
  }, [user])

  const save = useMutation({
    mutationFn: () => {
      if (role === 'member' && teamIDs.length === 0) {
        return Promise.reject(new Error('Choose at least one team for this member.'))
      }
      return api.updateUser(id, { role, team_ids: teamIDs })
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['users'] })
      qc.invalidateQueries({ queryKey: ['user', id] })
      navigate({ to: '/settings/people' })
    },
  })
  const disable = useMutation({
    mutationFn: () => api.updateUser(id, { disabled: !user!.disabled }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['users'] })
      qc.invalidateQueries({ queryKey: ['user', id] })
    },
  })

  const status = detailStatus(userQ, 'Person not found.', 'Could not load this person.')
  if (status.kind === 'loading') return <p className="text-sm text-muted-foreground">{status.text}</p>
  if (status.kind !== 'ok' || !user) return <p className="text-sm text-destructive">{status.text}</p>

  return (
    <div>
      <SettingsBreadcrumb crumbs={[{ label: 'People', to: '/settings/people' }, { label: user.email }]} />
      <div className="mb-6 flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight">{user.email}</h1>
          <div className="mt-1.5 flex flex-wrap gap-1.5">
            <Badge>{user.role}</Badge>
            {user.disabled ? <Badge>disabled</Badge> : null}
            {user.team_names.map((n) => (
              <Badge key={n}>{n}</Badge>
            ))}
          </div>
        </div>
        <ActionsMenu>
          <DropdownMenuItem disabled={disable.isPending} onSelect={() => disable.mutate()}>
            {user.disabled ? <CircleCheck /> : <Ban />}
            {user.disabled ? 'Enable' : 'Disable'}
          </DropdownMenuItem>
        </ActionsMenu>
      </div>
      <Card className="grid gap-3">
        <Field label="Role">
          <SelectBox
            value={role}
            onValueChange={(v) => setRole(v as User['role'])}
            options={[
              { value: 'member', label: 'Member' },
              { value: 'owner', label: 'Owner' },
            ]}
          />
        </Field>
        <Field label="Teams">
          <MultiSelect
            placeholder="Select"
            options={(teams.data ?? []).map((t) => ({ value: t.id, label: t.name }))}
            value={teamIDs}
            onChange={setTeamIDs}
          />
        </Field>
        {save.error ? <p className="text-sm text-destructive">{save.error.message}</p> : null}
        {disable.error ? <p className="text-sm text-destructive">{disable.error.message}</p> : null}
        <div className="flex gap-2">
          <Button type="button" variant="outline" onClick={() => navigate({ to: '/settings/people' })}>
            Cancel
          </Button>
          <Button onClick={() => save.mutate()} disabled={save.isPending}>
            {save.isPending ? 'Saving…' : 'Save'}
          </Button>
        </div>
      </Card>
    </div>
  )
}
