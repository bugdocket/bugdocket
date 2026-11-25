import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { CircleAlert } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Field, SelectBox } from '@/components/Field'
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
  const [slack, setSlack] = useState('')
  const [linear, setLinear] = useState('')

  useEffect(() => {
    if (!org.data) return
    setName(org.data.name)
    setDefaultProject(org.data.default_project_id ?? '')
    setSlack(org.data.slack_bot_token ?? '')
    setLinear(org.data.linear_api_key ?? '')
  }, [org.data])

  const save = useMutation({
    mutationFn: () =>
      api.updateOrg({
        name,
        default_project_id: defaultProject || null,
        slack_bot_token: slack,
        linear_api_key: linear,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['org'] })
      qc.invalidateQueries({ queryKey: ['projects'] })
    },
  })

  if (org.isLoading) return <p className="text-sm text-muted-foreground">Loading…</p>

  return (
    <Card className="max-w-xl">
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
        <Field label="Slack bot token (optional)">
          <Input
            type="password"
            autoComplete="off"
            value={slack}
            onChange={(e) => setSlack(e.target.value)}
            placeholder="xoxb-…"
          />
          <p className="text-xs text-muted-foreground">
            Bot User OAuth Token from your Slack app (needs <code>chat:write</code>). Each team still needs a
            channel, and the bot must be invited there.
          </p>
        </Field>
        <Field label="Linear API key (optional)">
          <Input
            type="password"
            autoComplete="off"
            value={linear}
            onChange={(e) => setLinear(e.target.value)}
            placeholder="lin_api_…"
          />
          <p className="text-xs text-muted-foreground">
            Reused when a team files a Linear issue. Each team still needs a Linear team id.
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
  )
}
