import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate } from '@tanstack/react-router'
import { Archive, FolderOpen } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Field, SelectBox } from '@/components/Field'
import { Shell } from '@/components/Shell'
import { ActionsMenu } from '@/components/PageToolbar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'

export function ProjectDetailPage({ projectKey }: { projectKey: string }) {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const boot = useQuery({ queryKey: ['bootstrap'], queryFn: api.bootstrap })
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const teams = useQuery({ queryKey: ['teams'], queryFn: api.teams })
  const project = projects.data?.find((p) => p.key === projectKey)
  const owner = boot.data?.user?.role === 'owner'
  const [name, setName] = useState('')
  const [teamID, setTeamID] = useState('')
  const [slack, setSlack] = useState('')
  const [quiet, setQuiet] = useState('')

  useEffect(() => {
    if (!project) return
    setName(project.name)
    setTeamID(project.team_id)
    setSlack(project.slack_channel_id ?? '')
    setQuiet((project.slack_quiet_environments ?? []).join(', '))
  }, [project])

  const save = useMutation({
    mutationFn: () =>
      api.updateProject(project!.id, {
        name,
        team_id: teamID,
        slack_channel_id: slack,
        slack_quiet_environments: quiet
          .split(',')
          .map((s) => s.trim())
          .filter(Boolean),
      }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['projects'] }),
  })
  const archive = useMutation({
    mutationFn: () => api.archiveProject(project!.id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['projects'] })
      navigate({ to: '/projects' })
    },
  })

  if (projects.isLoading) {
    return (
      <Shell>
        <p className="text-sm text-muted-foreground">Loading…</p>
      </Shell>
    )
  }
  if (!project) {
    return (
      <Shell>
        <p className="text-sm text-destructive">Project not found.</p>
      </Shell>
    )
  }

  return (
    <Shell>
      <Link to="/projects" activeOptions={{ exact: true }} className="text-sm text-muted-foreground hover:underline">
        ← Projects
      </Link>
      <div className="mt-3 mb-6 flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="flex flex-wrap items-baseline gap-2 text-xl font-semibold tracking-tight">
            <span className="font-mono">{project.key}</span>
            <span>{project.name}</span>
          </h1>
          <div className="mt-1.5 flex flex-wrap gap-1.5">
            <Badge kind="Team">{project.team_name}</Badge>
            {project.is_default ? <Badge kind="Default">yes</Badge> : null}
          </div>
        </div>
        <ActionsMenu>
          <DropdownMenuItem
            onSelect={() => navigate({ to: '/projects/$key', params: { key: project.key } })}
          >
            <FolderOpen />
            Open issues
          </DropdownMenuItem>
          {owner ? (
            <DropdownMenuItem
              variant="destructive"
              disabled={archive.isPending || project.is_default}
              onSelect={() => {
                if (
                  confirm(
                    `Archive ${project.key}? Its issues stay and become unassigned. Routing rules that send events here will be disabled.`,
                  )
                )
                  archive.mutate()
              }}
            >
              <Archive />
              Archive
            </DropdownMenuItem>
          ) : null}
        </ActionsMenu>
      </div>
      <Card className="grid max-w-xl gap-3">
        <Field label="Name">
          <Input value={name} onChange={(e) => setName(e.target.value)} disabled={!owner} />
        </Field>
        <Field label="Team">
          <SelectBox
            value={teamID}
            onValueChange={setTeamID}
            disabled={!owner}
            options={(teams.data ?? []).map((t) => ({ value: t.id, label: t.name }))}
          />
        </Field>
        <Field label="Key">
          <Input value={project.key} disabled />
        </Field>
        {owner ? (
          <>
            <Field label="Slack channel (optional)">
              <Input
                value={slack}
                onChange={(e) => setSlack(e.target.value)}
                placeholder="use organisation default"
              />
              <p className="text-xs text-muted-foreground">
                Channel id or #name. Leave empty to use the organisation default.
              </p>
            </Field>
            <Field label="Quiet Slack environments (optional)">
              <Input
                value={quiet}
                onChange={(e) => setQuiet(e.target.value)}
                placeholder="staging, test"
              />
              <p className="text-xs text-muted-foreground">
                Comma-separated. Leave empty to notify every environment. Matching is case-insensitive.
              </p>
            </Field>
          </>
        ) : null}
        <p className="text-sm text-muted-foreground">{project.open_count} open issues</p>
        {save.error ? <p className="text-sm text-destructive">{save.error.message}</p> : null}
        {archive.error ? <p className="text-sm text-destructive">{archive.error.message}</p> : null}
        {owner ? (
          <Button className="w-fit" onClick={() => save.mutate()} disabled={save.isPending}>
            {save.isPending ? 'Saving…' : 'Save'}
          </Button>
        ) : null}
      </Card>
    </Shell>
  )
}
