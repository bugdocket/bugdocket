import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Trash2 } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Field, SelectBox } from '@/components/Field'
import { ActionsMenu } from '@/components/PageToolbar'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'
import { detailStatus } from '@/lib/detail'

export function RewriteRuleDetailPage({ id }: { id: string }) {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const ruleQ = useQuery({ queryKey: ['grouping-rewrite-rule', id], queryFn: () => api.groupingRewriteRule(id) })
  const rule = ruleQ.data
  const [name, setName] = useState('')
  const [pattern, setPattern] = useState('')
  const [replacement, setReplacement] = useState('')
  const [enabled, setEnabled] = useState(true)

  useEffect(() => {
    if (!rule) return
    setName(rule.name)
    setPattern(rule.pattern)
    setReplacement(rule.replacement)
    setEnabled(rule.enabled)
  }, [rule])

  const save = useMutation({
    mutationFn: () => api.updateGroupingRewriteRule(id, { name, pattern, replacement, enabled }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['grouping-rewrite-rules'] })
      qc.invalidateQueries({ queryKey: ['grouping-rewrite-rule', id] })
      navigate({ to: '/settings/grouping' })
    },
  })
  const del = useMutation({
    mutationFn: () => api.deleteGroupingRewriteRule(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['grouping-rewrite-rules'] })
      qc.invalidateQueries({ queryKey: ['grouping-rewrite-rule', id] })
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
        <Field label="Pattern">
          <Input value={pattern} onChange={(e) => setPattern(e.target.value)} placeholder="booking <hex>" />
        </Field>
        <p className="text-xs text-muted-foreground">
          Matched against the message after built-in normalisation, so a hash is already {'<hex>'}.
        </p>
        <Field label="Replacement">
          <Input value={replacement} onChange={(e) => setReplacement(e.target.value)} />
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
