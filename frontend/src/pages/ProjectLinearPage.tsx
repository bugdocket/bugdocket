import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate } from '@tanstack/react-router'
import { useEffect, useState } from 'react'
import { Field, SelectBox } from '@/components/Field'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { api } from '@/lib/api'

export function ProjectLinearPage({ projectKey }: { projectKey: string }) {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const boot = useQuery({ queryKey: ['bootstrap'], queryFn: api.bootstrap })
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const teams = useQuery({ queryKey: ['teams'], queryFn: api.teams })
  const project = projects.data?.find((p) => p.key === projectKey)
  const owner = boot.data?.user?.role === 'owner'
  const [linearProject, setLinearProject] = useState('')
  const org = useQuery({ queryKey: ['org'], queryFn: api.org, enabled: owner })
  const bugdocketTeam = (teams.data ?? []).find((t) => t.id === project?.team_id)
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
    setLinearProject(project.linear_project_id ?? '')
  }, [project])

  const save = useMutation({
    mutationFn: () =>
      api.updateProject(project!.id, {
        name: project!.name,
        team_id: project!.team_id,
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
    <div>
      <Link
        to="/projects/$key/detail/integrations"
        params={{ key: projectKey }}
        activeOptions={{ exact: true }}
        className="text-sm text-muted-foreground hover:underline"
      >
        ← Integrations
      </Link>
      <h2 className="mt-3 mb-6 text-lg font-semibold tracking-tight">Linear</h2>
      <Card className="grid max-w-xl gap-3">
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
        {save.error ? <p className="text-sm text-destructive">{save.error.message}</p> : null}
        {save.isSuccess ? <p className="text-sm text-muted-foreground">Saved.</p> : null}
        <div className="flex gap-2">
          <Button
            type="button"
            variant="outline"
            onClick={() => navigate({ to: '/projects/$key/detail/integrations', params: { key: projectKey } })}
          >
            Cancel
          </Button>
          {owner ? (
            <Button onClick={() => save.mutate()} disabled={save.isPending}>
              {save.isPending ? 'Saving…' : 'Save'}
            </Button>
          ) : null}
        </div>
      </Card>
    </div>
  )
}
