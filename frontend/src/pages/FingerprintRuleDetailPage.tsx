import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Trash2 } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Field, SelectBox } from '@/components/Field'
import { emptyFingerprintCond, FingerprintConditionsEditor } from '@/components/FingerprintConditionsEditor'
import { ActionsMenu } from '@/components/PageToolbar'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { api, type GroupingFingerprintCondition } from '@/lib/api'
import { detailStatus } from '@/lib/detail'
import { splitParts } from './FingerprintRuleNewPage'

export function FingerprintRuleDetailPage({ id }: { id: string }) {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const ruleQ = useQuery({
    queryKey: ['grouping-fingerprint-rule', id],
    queryFn: () => api.groupingFingerprintRule(id),
  })
  const rule = ruleQ.data
  const [name, setName] = useState('')
  const [title, setTitle] = useState('')
  const [parts, setParts] = useState('')
  const [enabled, setEnabled] = useState(true)
  const [conditions, setConditions] = useState<GroupingFingerprintCondition[]>([emptyFingerprintCond()])

  useEffect(() => {
    if (!rule) return
    setName(rule.name)
    setTitle(rule.title)
    setParts(rule.fingerprint.join(', '))
    setEnabled(rule.enabled)
    setConditions(rule.conditions?.all ?? [emptyFingerprintCond()])
  }, [rule])

  const save = useMutation({
    mutationFn: () =>
      api.updateGroupingFingerprintRule(id, {
        name,
        enabled,
        conditions: { all: conditions },
        fingerprint: splitParts(parts),
        title,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['grouping-fingerprint-rules'] })
      qc.invalidateQueries({ queryKey: ['grouping-fingerprint-rule', id] })
      navigate({ to: '/settings/grouping' })
    },
  })
  const del = useMutation({
    mutationFn: () => api.deleteGroupingFingerprintRule(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['grouping-fingerprint-rules'] })
      qc.invalidateQueries({ queryKey: ['grouping-fingerprint-rule', id] })
      navigate({ to: '/settings/grouping' })
    },
  })

  const status = detailStatus(ruleQ, 'Rule not found.', 'Could not load this rule.')
  if (status.kind === 'loading') return <p className="text-sm text-muted-foreground">{status.text}</p>
  if (status.kind !== 'ok' || !rule) return <p className="text-sm text-destructive">{status.text}</p>

  return (
    <div>
      <SettingsBreadcrumb crumbs={[{ label: 'Grouping', to: '/settings/grouping' }, { label: rule.name }]} />
      <div className="mb-6 flex flex-wrap items-start justify-between gap-3">
        <h1 className="text-xl font-semibold tracking-tight">{rule.name}</h1>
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
        <FingerprintConditionsEditor conditions={conditions} onChange={setConditions} />
        <Field label="Fingerprint">
          <Input value={parts} onChange={(e) => setParts(e.target.value)} />
        </Field>
        <Field label="Title">
          <Input value={title} onChange={(e) => setTitle(e.target.value)} />
        </Field>
        {save.error ? <p className="text-sm text-destructive">{save.error.message}</p> : null}
        {del.error ? <p className="text-sm text-destructive">{del.error.message}</p> : null}
        <div className="flex gap-2">
          <Button type="button" variant="outline" onClick={() => navigate({ to: '/settings/grouping' })}>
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
