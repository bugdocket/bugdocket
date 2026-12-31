import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { CircleAlert } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Field, SelectBox } from '@/components/Field'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'

export function OrgPage() {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const org = useQuery({ queryKey: ['org'], queryFn: api.org })
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const [name, setName] = useState('')
  const [defaultProject, setDefaultProject] = useState('')

  useEffect(() => {
    if (!org.data) return
    setName(org.data.name)
    setDefaultProject(org.data.default_project_id ?? '')
  }, [org.data])

  const save = useMutation({
    mutationFn: () =>
      api.updateOrg({
        name,
        default_project_id: defaultProject || null,
        linear_api_key: org.data?.linear_api_key ?? '',
        linear_team_id: org.data?.linear_team_id ?? '',
        slack_bot_token: org.data?.slack_bot_token ?? '',
        slack_channel_id: org.data?.slack_channel_id ?? '',
        slack_notify_resolved: org.data?.slack_notify_resolved ?? false,
        slack_notify_assigned: org.data?.slack_notify_assigned ?? false,
        slack_notify_muted: org.data?.slack_notify_muted ?? false,
        slack_notify_commented: org.data?.slack_notify_commented ?? false,
        slack_message_fields: org.data?.slack_message_fields,
        linear_sync_comments: org.data?.linear_sync_comments ?? false,
        linear_poll_interval_seconds: org.data?.linear_poll_interval_seconds ?? 30,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['org'] })
      qc.invalidateQueries({ queryKey: ['projects'] })
      navigate({ to: '/settings' })
    },
  })

  if (org.isLoading) return <p className="text-sm text-muted-foreground">Loading…</p>
  if (org.isError || !org.data) return <p className="text-sm text-destructive">Could not load organisation.</p>

  return (
    <>
      <SettingsBreadcrumb crumbs={[{ label: 'Organisation' }]} />
      <div className="mb-4">
        <h1 className="text-xl font-semibold tracking-tight">Organisation</h1>
        <p className="mt-1 text-sm text-muted-foreground">Name and the default project for unmatched events.</p>
      </div>
      <Card>
        <form
          className="grid gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            save.mutate()
          }}
        >
          <Field label="Organisation name">
            <Input value={name} onChange={(e) => setName(e.target.value)} required />
          </Field>
          <Field label="Default project">
            <SelectBox
              value={defaultProject}
              onValueChange={setDefaultProject}
              options={[
                { value: '', label: 'None — unmatched stay unassigned' },
                ...(projects.data ?? []).map((p) => ({ value: p.id, label: `${p.key} · ${p.name}` })),
              ]}
            />
            <p className="text-xs text-muted-foreground">
              If set, unmatched events land here. Otherwise they stay unassigned on the main Issues page. You
              cannot archive this project until you pick another or none.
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
          <Button type="button" variant="outline" onClick={() => navigate({ to: '/settings' })}>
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
