import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { CircleAlert } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Field, SecretInput, SelectBox } from '@/components/Field'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'
import { useDebouncedValue } from '@/lib/use-debounced-value'

const defaultLinearPollSeconds = 30

export function LinearPage() {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const org = useQuery({ queryKey: ['org'], queryFn: api.org })
  const [linear, setLinear] = useState('')
  const [linearTeam, setLinearTeam] = useState('')
  const [syncComments, setSyncComments] = useState(false)
  const [pollSeconds, setPollSeconds] = useState(String(defaultLinearPollSeconds))
  const lookupKey = useDebouncedValue(linear.trim(), 300)
  const linearTeams = useQuery({
    queryKey: ['linear-teams', lookupKey],
    queryFn: () => api.previewLinearTeams(lookupKey),
    enabled: lookupKey !== '',
  })

  useEffect(() => {
    if (!org.data) return
    setLinear(org.data.linear_api_key ?? '')
    setLinearTeam(org.data.linear_team_id ?? '')
    setSyncComments(org.data.linear_sync_comments)
    setPollSeconds(String(org.data.linear_poll_interval_seconds || defaultLinearPollSeconds))
  }, [org.data])

  const save = useMutation({
    mutationFn: () =>
      api.updateOrg({
        name: org.data!.name,
        default_project_id: org.data!.default_project_id,
        linear_api_key: linear,
        linear_team_id: linearTeam,
        slack_bot_token: org.data?.slack_bot_token ?? '',
        slack_channel_id: org.data?.slack_channel_id ?? '',
        slack_notify_resolved: org.data?.slack_notify_resolved ?? false,
        slack_notify_assigned: org.data?.slack_notify_assigned ?? false,
        slack_notify_muted: org.data?.slack_notify_muted ?? false,
        slack_notify_commented: org.data?.slack_notify_commented ?? false,
        slack_message_fields: org.data?.slack_message_fields,
        linear_sync_comments: syncComments,
        linear_poll_interval_seconds: Number(pollSeconds),
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['org'] })
      qc.invalidateQueries({ queryKey: ['linear-teams'] })
      qc.invalidateQueries({ queryKey: ['bootstrap'] })
      navigate({ to: '/settings/integrations' })
    },
  })

  if (org.isLoading) return <p className="text-sm text-muted-foreground">Loading…</p>
  if (!org.data) return <p className="text-sm text-destructive">Could not load organisation.</p>

  const teamsReady = lookupKey !== '' && linear.trim() === lookupKey && linearTeams.isSuccess
  const teamHelp = linearTeams.error
    ? linearTeams.error.message
    : lookupKey !== '' && !teamsReady
      ? 'Loading Linear teams…'
      : 'Used when a BugDocket team does not set its own.'

  return (
    <>
      <SettingsBreadcrumb crumbs={[{ label: 'Integrations', to: '/settings/integrations' }, { label: 'Linear' }]} />
      <h1 className="mb-6 text-xl font-semibold tracking-tight">Linear</h1>
      <Card>
        <form
          className="grid gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            save.mutate()
          }}
        >
          <Field label="Linear API key (optional)">
            <SecretInput
              secret="Linear API key"
              value={linear}
              onChange={(value) => {
                setLinear(value)
                if (value.trim() !== linear.trim()) setLinearTeam('')
              }}
              placeholder="lin_api_…"
            />
            <p className="text-xs text-muted-foreground">
              Personal API key from Linear settings. After an issue is filed, the owner and the done state stay in
              sync with Linear. People match by email.
            </p>
          </Field>
          <Field label="Default Linear team">
            <SelectBox
              aria-label="Default Linear team"
              value={linearTeam}
              onValueChange={setLinearTeam}
              disabled={!teamsReady}
              options={[
                { value: '', label: 'None' },
                ...(linearTeams.data ?? []).map((t) => ({ value: t.id, label: t.name })),
                ...(linearTeam && !(linearTeams.data ?? []).some((t) => t.id === linearTeam)
                  ? [{ value: linearTeam, label: org.data?.linear_team_name || linearTeam }]
                  : []),
              ]}
            />
            <p className="text-xs text-muted-foreground">{teamHelp}</p>
          </Field>
          <Field label="Read Linear every (seconds)">
            <Input
              type="number"
              min={1}
              max={3600}
              step={1}
              inputMode="numeric"
              aria-label="Read Linear every (seconds)"
              value={pollSeconds}
              onChange={(e) => setPollSeconds(e.target.value)}
            />
            <p className="text-xs text-muted-foreground">
              While an issue is open, Bugdocket reads that Linear ticket again this often. Default 30.
            </p>
          </Field>
          <Field label="Comments">
            <label className="flex items-start gap-2 text-sm">
              <input
                type="checkbox"
                className="mt-0.5 size-4"
                checked={syncComments}
                onChange={(e) => setSyncComments(e.target.checked)}
              />
              <span>Copy comments to Linear</span>
            </label>
            <p className="text-xs text-muted-foreground">
              Off unless you turn it on. A project can override this. The Linear comment is attributed as From
              name (email) via Bugdocket. An edit updates that Linear comment. Nothing is posted until that issue
              has been filed.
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
            <Button type="button" variant="outline" onClick={() => navigate({ to: '/settings/integrations' })}>
              Cancel
            </Button>
            <Button type="submit" disabled={save.isPending}>
              {save.isPending ? 'Saving…' : 'Save'}
            </Button>
          </div>
        </form>
      </Card>
    </>
  )
}
