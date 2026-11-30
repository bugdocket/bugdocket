import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { CircleAlert } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Field, SecretInput, SelectBox } from '@/components/Field'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'

export function OrgPage() {
  const qc = useQueryClient()
  const org = useQuery({ queryKey: ['org'], queryFn: api.org })
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const [name, setName] = useState('')
  const [defaultProject, setDefaultProject] = useState('')
  const [linear, setLinear] = useState('')
  const [linearTeam, setLinearTeam] = useState('')
  const savedKey = org.data?.linear_api_key ?? ''
  const keyDirty = linear !== savedKey
  const linearTeams = useQuery({
    queryKey: ['linear-teams'],
    queryFn: api.linearTeams,
    enabled: !!savedKey && !keyDirty,
  })

  useEffect(() => {
    if (!org.data) return
    setName(org.data.name)
    setDefaultProject(org.data.default_project_id ?? '')
    setLinear(org.data.linear_api_key ?? '')
    setLinearTeam(org.data.linear_team_id ?? '')
  }, [org.data])

  const save = useMutation({
    mutationFn: () =>
      api.updateOrg({
        name,
        default_project_id: defaultProject || null,
        linear_api_key: linear,
        linear_team_id: linearTeam,
        slack_bot_token: org.data?.slack_bot_token ?? '',
        slack_channel_id: org.data?.slack_channel_id ?? '',
        slack_notify_resolved: org.data?.slack_notify_resolved ?? false,
        slack_notify_assigned: org.data?.slack_notify_assigned ?? false,
        slack_notify_muted: org.data?.slack_notify_muted ?? false,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['org'] })
      qc.invalidateQueries({ queryKey: ['projects'] })
      qc.invalidateQueries({ queryKey: ['linear-teams'] })
    },
  })

  if (org.isLoading) return <p className="text-sm text-muted-foreground">Loading…</p>

  return (
    <>
      <SettingsBreadcrumb crumbs={[{ label: 'Organisation' }]} />
      <div className="mb-4">
        <h1 className="text-xl font-semibold tracking-tight">Organisation</h1>
        <p className="mt-1 text-sm text-muted-foreground">Name, default project, and Linear filing.</p>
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
        <Field label="Linear API key (optional)">
          <SecretInput secret="Linear API key" value={linear} onChange={setLinear} placeholder="lin_api_…" />
          <p className="text-xs text-muted-foreground">Personal API key from Linear settings.</p>
        </Field>
        <Field label="Default Linear team">
          <SelectBox
            aria-label="Default Linear team"
            value={linearTeam}
            onValueChange={setLinearTeam}
            disabled={!savedKey || keyDirty || linearTeams.isLoading}
            options={[
              { value: '', label: 'None' },
              ...(linearTeams.data ?? []).map((t) => ({ value: t.id, label: t.name })),
              ...(linearTeam && !(linearTeams.data ?? []).some((t) => t.id === linearTeam)
                ? [{ value: linearTeam, label: org.data?.linear_team_name || linearTeam }]
                : []),
            ]}
          />
          <p className="text-xs text-muted-foreground">
            {keyDirty
              ? 'Save the key to refresh teams.'
              : 'Used when a BugDocket team does not set its own.'}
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
        {save.isSuccess ? <p className="text-sm text-muted-foreground">Saved.</p> : null}
        <Button type="submit" className="w-fit" disabled={save.isPending}>
          {save.isPending ? 'Saving…' : 'Save'}
        </Button>
      </form>
    </Card>
    </>
  )
}
