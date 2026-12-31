import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Archive } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Field, SelectBox } from '@/components/Field'
import { ActionsMenu } from '@/components/PageToolbar'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'
import { detailStatus } from '@/lib/detail'

export function TeamDetailPage({ id }: { id: string }) {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const teamQ = useQuery({ queryKey: ['team', id], queryFn: () => api.team(id) })
  const team = teamQ.data
  const [name, setName] = useState('')
  const [linear, setLinear] = useState('')
  const org = useQuery({ queryKey: ['org'], queryFn: api.org })
  const savedKey = org.data?.linear_api_key ?? ''
  const linearTeams = useQuery({
    queryKey: ['linear-teams'],
    queryFn: api.linearTeams,
    enabled: !!savedKey,
  })

  useEffect(() => {
    if (!team) return
    setName(team.name)
    setLinear(team.linear_team_id ?? '')
  }, [team])

  const save = useMutation({
    mutationFn: () => api.updateTeam(id, { name, linear_team_id: linear }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['teams'] })
      qc.invalidateQueries({ queryKey: ['team', id] })
      navigate({ to: '/settings/teams' })
    },
  })
  const archive = useMutation({
    mutationFn: () => api.archiveTeam(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['teams'] })
      qc.invalidateQueries({ queryKey: ['projects'] })
      navigate({ to: '/settings/teams' })
    },
  })

  const status = detailStatus(teamQ, 'Team not found.', 'Could not load this team.')
  if (status.kind === 'loading') return <p className="text-sm text-muted-foreground">{status.text}</p>
  if (status.kind !== 'ok' || !team) return <p className="text-sm text-destructive">{status.text}</p>

  return (
    <div>
      <SettingsBreadcrumb crumbs={[{ label: 'Teams', to: '/settings/teams' }, { label: team.name }]} />
      <div className="mb-6 flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight">{team.name}</h1>
          <p className="text-sm text-muted-foreground">
            {team.member_count} members · {team.project_count} projects
          </p>
        </div>
        <ActionsMenu>
          <DropdownMenuItem
            variant="destructive"
            disabled={archive.isPending}
            onSelect={() => {
              if (
                confirm(
                  `Archive ${team.name}? Its projects will be archived, issues stay unassigned, and routing rules that target those projects will be disabled.`,
                )
              )
                archive.mutate()
            }}
          >
            <Archive />
            Archive
          </DropdownMenuItem>
        </ActionsMenu>
      </div>
      <Card className="grid gap-3">
        <Field label="Name">
          <Input value={name} onChange={(e) => setName(e.target.value)} />
        </Field>
        <Field label="Linear team">
          <SelectBox
            aria-label="Linear team"
            value={linear}
            onValueChange={setLinear}
            disabled={!savedKey}
            options={[
              {
                value: '',
                label: org.data?.linear_team_name
                  ? `Organisation default (${org.data.linear_team_name})`
                  : 'Organisation default',
              },
              ...(linearTeams.data ?? []).map((t) => ({ value: t.id, label: t.name })),
            ]}
          />
          <p className="text-xs text-muted-foreground">
            {savedKey
              ? 'Issues on this team are filed to this Linear team.'
              : 'Add Linear under Integrations first.'}
          </p>
        </Field>
        {save.error ? (
          <p role="alert" className="text-sm text-destructive">
            {save.error.message}
          </p>
        ) : null}
        {archive.error ? <p className="text-sm text-destructive">{archive.error.message}</p> : null}
        <div className="flex gap-2">
          <Button type="button" variant="outline" onClick={() => navigate({ to: '/settings/teams' })}>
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
