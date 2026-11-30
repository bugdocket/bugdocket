import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Field, SelectBox } from '@/components/Field'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'

export function ProjectDetailPage({ projectKey }: { projectKey: string }) {
  const qc = useQueryClient()
  const boot = useQuery({ queryKey: ['bootstrap'], queryFn: api.bootstrap })
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const teams = useQuery({ queryKey: ['teams'], queryFn: api.teams })
  const project = projects.data?.find((p) => p.key === projectKey)
  const owner = boot.data?.user?.role === 'owner'
  const [name, setName] = useState('')
  const [teamID, setTeamID] = useState('')
  const [linearProject, setLinearProject] = useState('')
  const org = useQuery({ queryKey: ['org'], queryFn: api.org, enabled: owner })
  const bugdocketTeam = (teams.data ?? []).find((t) => t.id === teamID)
  const effectiveTeamID = bugdocketTeam?.linear_team_id || org.data?.linear_team_id || ''
  const effectiveTeamName =
    (bugdocketTeam?.linear_team_id ? bugdocketTeam.linear_team_name : org.data?.linear_team_name) || ''
  const linearProjects = useQuery({
    queryKey: ['linear-projects', effectiveTeamID],
    queryFn: () => api.linearProjects(effectiveTeamID),
    enabled: owner && !!effectiveTeamID,
  })

  useEffect(() => {
    if (!project) return
    setName(project.name)
    setTeamID(project.team_id)
    setLinearProject(project.linear_project_id ?? '')
  }, [project])

  const save = useMutation({
    mutationFn: () =>
      api.updateProject(project!.id, {
        name,
        team_id: teamID,
        slack_channel_id: project!.slack_channel_id ?? '',
        slack_quiet_environments: project!.slack_quiet_environments,
        slack_notify_resolved: project!.slack_notify_resolved,
        slack_notify_assigned: project!.slack_notify_assigned,
        slack_notify_muted: project!.slack_notify_muted,
        linear_project_id: linearProject,
      }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['projects'] }),
  })

  if (!project) return null

  return (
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
      <Field label="Linear project">
        <SelectBox
          aria-label="Linear project"
          value={linearProject}
          onValueChange={setLinearProject}
          disabled={!owner || !effectiveTeamID}
          options={[
            { value: '', label: 'Not mapped' },
            ...(linearProjects.data ?? []).map((p) => ({ value: p.id, label: p.name })),
            ...(linearProject && !(linearProjects.data ?? []).some((p) => p.id === linearProject)
              ? [{ value: linearProject, label: project.linear_project_name || linearProject }]
              : []),
          ]}
        />
        <p className="text-xs text-muted-foreground">
          {effectiveTeamID
            ? `Required before issues here can be filed. Filed to the Linear team ${effectiveTeamName || 'selected above'}.`
            : 'Set a Linear team on the organisation or on this team first.'}
        </p>
      </Field>
      <p className="text-sm text-muted-foreground">{project.open_count} open issues</p>
      {save.error ? <p className="text-sm text-destructive">{save.error.message}</p> : null}
      {save.isSuccess ? <p className="text-sm text-muted-foreground">Saved.</p> : null}
      {owner ? (
        <Button className="w-fit" onClick={() => save.mutate()} disabled={save.isPending}>
          {save.isPending ? 'Saving…' : 'Save'}
        </Button>
      ) : null}
    </Card>
  )
}
