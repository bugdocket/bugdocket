import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate } from '@tanstack/react-router'
import { useEffect, useState } from 'react'
import { Field, SelectBox } from '@/components/Field'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'

function flagValue(v: boolean | null | undefined): string {
  if (v === true) return 'on'
  if (v === false) return 'off'
  return 'inherit'
}

function parseFlag(v: string): boolean | null {
  if (v === 'on') return true
  if (v === 'off') return false
  return null
}

const flagOptions = [
  { value: 'inherit', label: 'Use organisation default' },
  { value: 'on', label: 'On' },
  { value: 'off', label: 'Off' },
]

export function ProjectSlackPage({ projectKey }: { projectKey: string }) {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const boot = useQuery({ queryKey: ['bootstrap'], queryFn: api.bootstrap })
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const project = projects.data?.find((p) => p.key === projectKey)
  const owner = boot.data?.user?.role === 'owner'
  const [slack, setSlack] = useState('')
  const [quiet, setQuiet] = useState('')
  const [notifyResolved, setNotifyResolved] = useState('inherit')
  const [notifyAssigned, setNotifyAssigned] = useState('inherit')
  const [notifyMuted, setNotifyMuted] = useState('inherit')

  useEffect(() => {
    if (!project) return
    setSlack(project.slack_channel_id ?? '')
    setQuiet((project.slack_quiet_environments ?? []).join(', '))
    setNotifyResolved(flagValue(project.slack_notify_resolved))
    setNotifyAssigned(flagValue(project.slack_notify_assigned))
    setNotifyMuted(flagValue(project.slack_notify_muted))
  }, [project])

  const save = useMutation({
    mutationFn: () =>
      api.updateProject(project!.id, {
        name: project!.name,
        team_id: project!.team_id,
        slack_channel_id: slack,
        slack_quiet_environments: quiet
          .split(',')
          .map((s) => s.trim())
          .filter(Boolean),
        slack_notify_resolved: parseFlag(notifyResolved),
        slack_notify_assigned: parseFlag(notifyAssigned),
        slack_notify_muted: parseFlag(notifyMuted),
        linear_project_id: project!.linear_project_id ?? '',
      }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['projects'] }),
  })

  if (!project) return null

  return (
    <div>
      <Link
        to="/projects/$key/detail/notifications"
        params={{ key: projectKey }}
        activeOptions={{ exact: true }}
        className="text-sm text-muted-foreground hover:underline"
      >
        ← Notification services
      </Link>
      <h2 className="mt-3 mb-6 text-lg font-semibold tracking-tight">Slack</h2>
    <Card className="grid max-w-xl gap-3">
      <Field label="Slack channel (optional)">
        <Input
          value={slack}
          onChange={(e) => setSlack(e.target.value)}
          placeholder="use organisation default"
          disabled={!owner}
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
          disabled={!owner}
        />
        <p className="text-xs text-muted-foreground">
          Comma-separated. Leave empty to notify every environment on new issues and regressions. Matching is
          case-insensitive.
        </p>
      </Field>
      <Field label="Notify when resolved or reopened">
        <SelectBox
          value={notifyResolved}
          onValueChange={setNotifyResolved}
          disabled={!owner}
          options={flagOptions}
        />
      </Field>
      <Field label="Notify when assigned or unassigned">
        <SelectBox
          value={notifyAssigned}
          onValueChange={setNotifyAssigned}
          disabled={!owner}
          options={flagOptions}
        />
      </Field>
      <Field label="Notify when muted or unmuted">
        <SelectBox
          value={notifyMuted}
          onValueChange={setNotifyMuted}
          disabled={!owner}
          options={flagOptions}
        />
        <p className="text-xs text-muted-foreground">
          Organisation defaults are off. Inherit uses those defaults. Quiet environments do not apply. Replies
          go in the original Slack thread. Mute says how long for.
        </p>
      </Field>
      {save.error ? <p className="text-sm text-destructive">{save.error.message}</p> : null}
      {save.isSuccess ? <p className="text-sm text-muted-foreground">Saved.</p> : null}
      <div className="flex gap-2">
        <Button
          type="button"
          variant="outline"
          onClick={() => navigate({ to: '/projects/$key/detail/notifications', params: { key: projectKey } })}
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
