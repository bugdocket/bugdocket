import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useEffect, useState } from 'react'
import { Field, SelectBox } from '@/components/Field'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'
import { errorMessage } from '@/lib/errors'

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

  useEffect(() => {
    if (!project) return
    setName(project.name)
    setTeamID(project.team_id)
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
        slack_notify_commented: project!.slack_notify_commented ?? null,
        slack_message_fields: project!.slack_message_fields ?? null,
        linear_project_id: project!.linear_project_id ?? '',
        linear_sync_comments: project!.linear_sync_comments ?? null,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['projects'] })
      navigate({ to: '/projects/$key/detail', params: { key: projectKey } })
    },
  })

  if (projects.isLoading) return <p className="text-sm text-muted-foreground">Loading…</p>
  if (projects.isError) {
    return <p className="text-sm text-destructive">{errorMessage(projects.error, 'Could not load this project.')}</p>
  }
  if (!project) return <p className="text-sm text-destructive">Project not found.</p>

  return (
    <div>
      <h2 className="mb-6 text-lg font-semibold tracking-tight">Project settings</h2>
      <Card className="grid gap-3">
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
        <p className="text-sm text-muted-foreground">{project.open_count} open issues</p>
        {save.error ? <p className="text-sm text-destructive">{save.error.message}</p> : null}
        <div className="flex gap-2">
          <Button
            type="button"
            variant="outline"
            onClick={() => navigate({ to: '/projects/$key/detail', params: { key: projectKey } })}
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
