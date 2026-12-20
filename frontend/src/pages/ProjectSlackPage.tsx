import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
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

function inheritLabel(orgDefault: boolean | undefined): string {
  if (orgDefault === true) return 'Use organisation default (On)'
  if (orgDefault === false) return 'Use organisation default (Off)'
  return 'Use organisation default'
}

function flagOptions(orgDefault: boolean | undefined) {
  return [
    { value: 'inherit', label: inheritLabel(orgDefault) },
    { value: 'on', label: 'On' },
    { value: 'off', label: 'Off' },
  ]
}

function channelHelp(orgChannel: string, orgReady: boolean): string {
  if (!orgReady) return 'Channel id or #name. Leave empty to use the organisation default.'
  if (orgChannel) return `Channel id or #name. Leave empty to use the organisation default, ${orgChannel}.`
  return 'Channel id or #name. Leave empty to use the organisation default. Set a default channel in organisation Slack settings.'
}

function channelPlaceholder(orgChannel: string): string {
  if (orgChannel) return `Use organisation default (${orgChannel})`
  return 'use organisation default'
}

export function ProjectSlackPage({ projectKey }: { projectKey: string }) {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const boot = useQuery({ queryKey: ['bootstrap'], queryFn: api.bootstrap })
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const project = projects.data?.find((p) => p.key === projectKey)
  const owner = boot.data?.user?.role === 'owner'
  const org = useQuery({ queryKey: ['org'], queryFn: api.org, enabled: owner })
  const orgChannel = org.data?.slack_channel_id?.trim() ?? ''
  const orgReady = Boolean(org.data)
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
      <h2 className="mb-6 text-lg font-semibold tracking-tight">Slack</h2>
    <Card className="grid max-w-xl gap-3">
      <Field label="Slack channel (optional)">
        <Input
          value={slack}
          onChange={(e) => setSlack(e.target.value)}
          placeholder={channelPlaceholder(orgChannel)}
          disabled={!owner}
        />
        <p className="text-xs text-muted-foreground">{channelHelp(orgChannel, orgReady)}</p>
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
          aria-label="Notify when resolved or reopened"
          value={notifyResolved}
          onValueChange={setNotifyResolved}
          disabled={!owner}
          options={flagOptions(org.data?.slack_notify_resolved)}
        />
      </Field>
      <Field label="Notify when assigned or unassigned">
        <SelectBox
          aria-label="Notify when assigned or unassigned"
          value={notifyAssigned}
          onValueChange={setNotifyAssigned}
          disabled={!owner}
          options={flagOptions(org.data?.slack_notify_assigned)}
        />
      </Field>
      <Field label="Notify when muted or unmuted">
        <SelectBox
          aria-label="Notify when muted or unmuted"
          value={notifyMuted}
          onValueChange={setNotifyMuted}
          disabled={!owner}
          options={flagOptions(org.data?.slack_notify_muted)}
        />
        <p className="text-xs text-muted-foreground">
          Quiet environments do not apply. Replies go in the original Slack thread. Mute says how long for.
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
