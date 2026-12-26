import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useEffect, useState } from 'react'
import { Field, SelectBox, SlackChannelInput } from '@/components/Field'
import { SlackMessageFields } from '@/components/SlackMessageFields'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'
import { defaultSlackMessageFields, type SlackMessageField } from '@/lib/slack-message-fields'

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

const messageFieldOptions = [
  { value: 'inherit', label: 'Use organisation default' },
  { value: 'custom', label: 'Custom for this project' },
]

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
  const channels = useQuery({
    queryKey: ['slack-channels'],
    queryFn: api.slackChannels,
    enabled: owner && Boolean(org.data?.slack_bot_token),
  })
  const [slack, setSlack] = useState('')
  const [quiet, setQuiet] = useState('')
  const [notifyResolved, setNotifyResolved] = useState('inherit')
  const [notifyAssigned, setNotifyAssigned] = useState('inherit')
  const [notifyMuted, setNotifyMuted] = useState('inherit')
  const [notifyCommented, setNotifyCommented] = useState('inherit')
  const [messageMode, setMessageMode] = useState('inherit')
  const [messageFields, setMessageFields] = useState<SlackMessageField[]>(defaultSlackMessageFields)

  useEffect(() => {
    if (!project) return
    setSlack(project.slack_channel_id ?? '')
    setQuiet((project.slack_quiet_environments ?? []).join(', '))
    setNotifyResolved(flagValue(project.slack_notify_resolved))
    setNotifyAssigned(flagValue(project.slack_notify_assigned))
    setNotifyMuted(flagValue(project.slack_notify_muted))
    setNotifyCommented(flagValue(project.slack_notify_commented))
    if (project.slack_message_fields != null) {
      setMessageMode('custom')
      setMessageFields(project.slack_message_fields)
    } else {
      setMessageMode('inherit')
    }
  }, [project])

  useEffect(() => {
    if (project?.slack_message_fields != null) return
    setMessageFields(org.data?.slack_message_fields ?? defaultSlackMessageFields)
  }, [org.data, project])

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
        slack_notify_commented: parseFlag(notifyCommented),
        slack_message_fields: messageMode === 'custom' ? messageFields : null,
        linear_project_id: project!.linear_project_id ?? '',
        linear_sync_comments: project!.linear_sync_comments ?? null,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['projects'] })
      navigate({ to: '/projects/$key/detail/notifications', params: { key: projectKey } })
    },
  })

  if (!project) return null

  return (
    <div>
      <h2 className="mb-6 text-lg font-semibold tracking-tight">Slack</h2>
    <Card className="grid max-w-xl gap-3">
      <Field label="Slack channel (optional)">
        <SlackChannelInput
          value={slack}
          onChange={setSlack}
          placeholder={channelPlaceholder(orgChannel)}
          disabled={!owner}
          channels={channels.data ?? []}
          listId="slack-project-channels"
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
      </Field>
      <Field label="Notify when a comment is added or edited">
        <SelectBox
          aria-label="Notify when a comment is added or edited"
          value={notifyCommented}
          onValueChange={setNotifyCommented}
          disabled={!owner}
          options={flagOptions(org.data?.slack_notify_commented)}
        />
        <p className="text-xs text-muted-foreground">
          Quiet environments do not apply. Replies go in the original Slack thread. Mute says how long for.
          A comment reply includes the author and the comment. An edit posts a new reply.
        </p>
      </Field>
      <Field label="Slack message fields">
        <SelectBox
          aria-label="Slack message fields"
          value={messageMode}
          onValueChange={(v) => {
            setMessageMode(v)
            if (v === 'custom' && project.slack_message_fields == null) {
              setMessageFields(org.data?.slack_message_fields ?? defaultSlackMessageFields)
            }
          }}
          disabled={!owner}
          options={messageFieldOptions}
        />
        {messageMode === 'custom' ? (
          <SlackMessageFields value={messageFields} onChange={setMessageFields} disabled={!owner} />
        ) : null}
        <p className="text-xs text-muted-foreground">
          Inherit uses the organisation list. Custom chooses which issue fields this project includes. The
          issue id and whether it is new or a regression are always included.
        </p>
      </Field>
      {save.error ? <p className="text-sm text-destructive">{save.error.message}</p> : null}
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
