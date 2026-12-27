import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { CircleAlert } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Field, SecretInput, SlackChannelInput } from '@/components/Field'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { SlackMessageFields } from '@/components/SlackMessageFields'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { api } from '@/lib/api'
import { defaultSlackMessageFields, type SlackMessageField } from '@/lib/slack-message-fields'
import { useDebouncedValue } from '@/lib/use-debounced-value'

export function SlackPage() {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const org = useQuery({ queryKey: ['org'], queryFn: api.org })
  const [slack, setSlack] = useState('')
  const [slackChannel, setSlackChannel] = useState('')
  const [notifyResolved, setNotifyResolved] = useState(false)
  const [notifyAssigned, setNotifyAssigned] = useState(false)
  const [notifyMuted, setNotifyMuted] = useState(false)
  const [notifyCommented, setNotifyCommented] = useState(false)
  const [messageFields, setMessageFields] = useState<SlackMessageField[]>(defaultSlackMessageFields)
  const lookupToken = useDebouncedValue(slack.trim(), 300)
  const channels = useQuery({
    queryKey: ['slack-channels', lookupToken],
    queryFn: () => api.previewSlackChannels(lookupToken),
    enabled: lookupToken.startsWith('xoxb-'),
  })

  useEffect(() => {
    if (!org.data) return
    setSlack(org.data.slack_bot_token ?? '')
    setSlackChannel(org.data.slack_channel_id ?? '')
    setNotifyResolved(org.data.slack_notify_resolved)
    setNotifyAssigned(org.data.slack_notify_assigned)
    setNotifyMuted(org.data.slack_notify_muted)
    setNotifyCommented(org.data.slack_notify_commented)
    setMessageFields(org.data.slack_message_fields ?? defaultSlackMessageFields)
  }, [org.data])

  const save = useMutation({
    mutationFn: () =>
      api.updateOrg({
        name: org.data!.name,
        default_project_id: org.data!.default_project_id,
        linear_api_key: org.data!.linear_api_key,
        linear_team_id: org.data!.linear_team_id ?? '',
        slack_bot_token: slack,
        slack_channel_id: slackChannel,
        slack_notify_resolved: notifyResolved,
        slack_notify_assigned: notifyAssigned,
        slack_notify_muted: notifyMuted,
        slack_notify_commented: notifyCommented,
        slack_message_fields: messageFields,
        linear_sync_comments: org.data!.linear_sync_comments,
        linear_poll_interval_seconds: org.data!.linear_poll_interval_seconds,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['org'] })
      qc.invalidateQueries({ queryKey: ['projects'] })
      navigate({ to: '/settings/notifications' })
    },
  })

  if (org.isLoading) return <p className="text-sm text-muted-foreground">Loading…</p>
  if (!org.data) return <p className="text-sm text-destructive">Could not load organisation.</p>

  return (
    <div>
      <SettingsBreadcrumb
        crumbs={[{ label: 'Notifications', to: '/settings/notifications' }, { label: 'Slack' }]}
      />
      <h1 className="mb-6 text-xl font-semibold tracking-tight">Slack</h1>
    <Card>
      <form
        className="grid gap-3"
        onSubmit={(e) => {
          e.preventDefault()
          save.mutate()
        }}
      >
        <Field label="Slack bot token (optional)">
          <SecretInput secret="Slack bot token" value={slack} onChange={setSlack} placeholder="xoxb-…" />
          <p className="text-xs text-muted-foreground">
            Bot User OAuth Token from your Slack app (needs <code>chat:write</code>,{' '}
            <code>channels:read</code>, and <code>reactions:write</code>). The bot must be invited to each
            channel you use.
          </p>
        </Field>
        <Field label="Default Slack channel (optional)">
          <SlackChannelInput
            value={slackChannel}
            onChange={setSlackChannel}
            placeholder="C… or #alerts"
            channels={channels.data ?? []}
            listId="slack-default-channels"
          />
          <p className="text-xs text-muted-foreground">
            {channels.error
              ? channels.error.message
              : 'Used when a project does not set its own channel. Pick a listed channel, or type an id or #name.'}
          </p>
        </Field>
        <Field label="Also notify">
          <label className="flex items-start gap-2 text-sm">
            <input
              type="checkbox"
              className="mt-0.5 size-4"
              checked={notifyResolved}
              onChange={(e) => setNotifyResolved(e.target.checked)}
            />
            <span>When an issue is resolved or reopened</span>
          </label>
          <label className="flex items-start gap-2 text-sm">
            <input
              type="checkbox"
              className="mt-0.5 size-4"
              checked={notifyAssigned}
              onChange={(e) => setNotifyAssigned(e.target.checked)}
            />
            <span>When an issue is assigned or unassigned</span>
          </label>
          <label className="flex items-start gap-2 text-sm">
            <input
              type="checkbox"
              className="mt-0.5 size-4"
              checked={notifyMuted}
              onChange={(e) => setNotifyMuted(e.target.checked)}
            />
            <span>When an issue is muted or unmuted</span>
          </label>
          <label className="flex items-start gap-2 text-sm">
            <input
              type="checkbox"
              className="mt-0.5 size-4"
              checked={notifyCommented}
              onChange={(e) => setNotifyCommented(e.target.checked)}
            />
            <span>When a comment is added or edited</span>
          </label>
          <p className="text-xs text-muted-foreground">
            New issues and regressions always notify. These extras reply in that Slack thread and add or remove
            an emoji on the original. A comment edit posts a new reply. They are off unless you turn them on. A
            project can override each one.
          </p>
        </Field>
        <Field label="Include in the Slack message">
          <SlackMessageFields value={messageFields} onChange={setMessageFields} />
          <p className="text-xs text-muted-foreground">
            The issue id and whether it is new or a regression are always included. Empty values are skipped.
            A project can use this list or set its own.
          </p>
        </Field>
        {save.error ? (
          <div
            role="alert"
            className="flex gap-2 rounded-md border border-destructive/40 bg-destructive/10 px-3 py-2 text-sm text-destructive"
          >
            <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden />
            <p>{save.error.message}</p>
          </div>
        ) : null}
        <div className="flex gap-2">
          <Button type="button" variant="outline" onClick={() => navigate({ to: '/settings/notifications' })}>
            Cancel
          </Button>
          <Button type="submit" disabled={save.isPending}>
            {save.isPending ? 'Saving…' : 'Save'}
          </Button>
        </div>
      </form>
    </Card>
    </div>
  )
}
