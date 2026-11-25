import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate } from '@tanstack/react-router'
import { Archive } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Field } from '@/components/Field'
import { ActionsMenu } from '@/components/PageToolbar'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'

export function TeamDetailPage({ id }: { id: string }) {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const teams = useQuery({ queryKey: ['teams'], queryFn: api.teams })
  const team = teams.data?.find((t) => t.id === id)
  const [name, setName] = useState('')
  const [slack, setSlack] = useState('')
  const [linear, setLinear] = useState('')

  useEffect(() => {
    if (!team) return
    setName(team.name)
    setSlack(team.slack_channel_id ?? '')
    setLinear(team.linear_team_id ?? '')
  }, [team])

  const save = useMutation({
    mutationFn: () => api.updateTeam(id, { name, slack_channel_id: slack, linear_team_id: linear }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['teams'] }),
  })
  const archive = useMutation({
    mutationFn: () => api.archiveTeam(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['teams'] })
      qc.invalidateQueries({ queryKey: ['projects'] })
      navigate({ to: '/settings/teams' })
    },
  })

  if (teams.isLoading) return <p className="text-sm text-muted-foreground">Loading…</p>
  if (!team) return <p className="text-sm text-destructive">Team not found.</p>

  return (
    <div>
      <Link to="/settings/teams" activeOptions={{ exact: true }} className="text-sm text-muted-foreground hover:underline">
        ← Teams
      </Link>
      <div className="mt-3 mb-6 flex flex-wrap items-start justify-between gap-3">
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
      <Card className="grid max-w-xl gap-3">
        <Field label="Name">
          <Input value={name} onChange={(e) => setName(e.target.value)} />
        </Field>
        <Field label="Slack channel (optional)">
          <Input value={slack} onChange={(e) => setSlack(e.target.value)} placeholder="C… or #alerts" />
          <p className="text-xs text-muted-foreground">
            Channel id or #name. Invite the bugdocket bot with /invite in that channel before notifications go out.
          </p>
        </Field>
        <Field label="Linear team id (optional)">
          <Input value={linear} onChange={(e) => setLinear(e.target.value)} placeholder="PAY" />
        </Field>
        {save.error ? (
          <p role="alert" className="text-sm text-destructive">
            {save.error.message}
          </p>
        ) : null}
        {archive.error ? <p className="text-sm text-destructive">{archive.error.message}</p> : null}
        <Button className="w-fit" onClick={() => save.mutate()} disabled={save.isPending}>
          {save.isPending ? 'Saving…' : 'Save'}
        </Button>
      </Card>
    </div>
  )
}
