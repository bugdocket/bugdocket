import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Trash2 } from 'lucide-react'
import { useEffect, useState } from 'react'
import { ConditionsEditor, emptyCond } from '@/components/ConditionsEditor'
import { Field, SelectBox } from '@/components/Field'
import { ActionsMenu } from '@/components/PageToolbar'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { api, type RuleCondition } from '@/lib/api'
import { detailStatus } from '@/lib/detail'

export function RuleDetailPage({ id }: { id: string }) {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const ruleQ = useQuery({ queryKey: ['routing-rule', id], queryFn: () => api.routingRule(id) })
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const rule = ruleQ.data
  const [name, setName] = useState('')
  const [projectID, setProjectID] = useState('')
  const [enabled, setEnabled] = useState(true)
  const [conditions, setConditions] = useState<RuleCondition[]>([emptyCond()])

  useEffect(() => {
    if (!rule) return
    setName(rule.name)
    setProjectID(rule.project_id)
    setEnabled(rule.enabled)
    setConditions(rule.conditions?.all ?? [emptyCond()])
  }, [rule])

  const save = useMutation({
    mutationFn: () =>
      api.updateRoutingRule(id, {
        name,
        project_id: projectID,
        enabled,
        conditions: { all: conditions },
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['routing-rules'] })
      qc.invalidateQueries({ queryKey: ['routing-rule', id] })
      navigate({ to: '/settings/rules' })
    },
  })
  const del = useMutation({
    mutationFn: () => api.deleteRoutingRule(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['routing-rules'] })
      qc.invalidateQueries({ queryKey: ['routing-rule', id] })
      navigate({ to: '/settings/rules' })
    },
  })

  const status = detailStatus(ruleQ, 'Rule not found.', 'Could not load this rule.')
  if (status.kind === 'loading') return <p className="text-sm text-muted-foreground">{status.text}</p>
  if (status.kind !== 'ok' || !rule) return <p className="text-sm text-destructive">{status.text}</p>

  const destOptions = (projects.data ?? []).map((p) => ({ value: p.id, label: `${p.key} · ${p.name}` }))
  if (!destOptions.some((o) => o.value === rule.project_id)) {
    destOptions.unshift({ value: rule.project_id, label: `${rule.project_name} (archived)` })
  }

  return (
    <div>
      <SettingsBreadcrumb crumbs={[{ label: 'Routing', to: '/settings/rules' }, { label: rule.name }]} />
      <div className="mb-6 flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight">{rule.name}</h1>
          <p className="text-sm text-muted-foreground">→ {rule.project_name}</p>
        </div>
        <ActionsMenu>
          <DropdownMenuItem
            variant="destructive"
            disabled={del.isPending}
            onSelect={() => {
              if (confirm(`Delete ${rule.name}?`)) del.mutate()
            }}
          >
            <Trash2 />
            Delete
          </DropdownMenuItem>
        </ActionsMenu>
      </div>
      <Card className="grid gap-3">
        <Field label="Name">
          <Input value={name} onChange={(e) => setName(e.target.value)} />
        </Field>
        <Field label="Destination">
          <SelectBox
            value={projectID}
            onValueChange={setProjectID}
            options={destOptions}
          />
        </Field>
        <Field label="Status">
          <SelectBox
            value={enabled ? 'enabled' : 'disabled'}
            onValueChange={(v) => setEnabled(v === 'enabled')}
            options={[
              { value: 'enabled', label: 'Enabled' },
              { value: 'disabled', label: 'Disabled' },
            ]}
          />
        </Field>
        <ConditionsEditor conditions={conditions} onChange={setConditions} />
        {save.error ? <p className="text-sm text-destructive">{save.error.message}</p> : null}
        {del.error ? <p className="text-sm text-destructive">{del.error.message}</p> : null}
        <div className="flex gap-2">
          <Button type="button" variant="outline" onClick={() => navigate({ to: '/settings/rules' })}>
            Cancel
          </Button>
          <Button onClick={() => save.mutate()} disabled={save.isPending}>
            {save.isPending ? 'Saving…' : 'Save'}
          </Button>
        </div>
      </Card>
    </div>
  )
}
