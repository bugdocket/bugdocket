import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { Field } from '@/components/Field'
import { emptyFingerprintCond, FingerprintConditionsEditor } from '@/components/FingerprintConditionsEditor'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { api, type GroupingFingerprintCondition } from '@/lib/api'

export function FingerprintRuleNewPage() {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const [name, setName] = useState('')
  const [title, setTitle] = useState('')
  const [parts, setParts] = useState('')
  const [conditions, setConditions] = useState<GroupingFingerprintCondition[]>([emptyFingerprintCond()])
  const create = useMutation({
    mutationFn: () =>
      api.createGroupingFingerprintRule({
        name,
        enabled: true,
        conditions: { all: conditions },
        fingerprint: splitParts(parts),
        title,
      }),
    onSuccess: (rule) => {
      qc.invalidateQueries({ queryKey: ['grouping-fingerprint-rules'] })
      navigate({ to: '/settings/grouping/fingerprint/$id', params: { id: rule.id } })
    },
  })

  return (
    <div>
      <SettingsBreadcrumb
        crumbs={[{ label: 'Grouping', to: '/settings/grouping' }, { label: 'New fingerprint rule' }]}
      />
      <h1 className="mb-6 text-xl font-semibold tracking-tight">New fingerprint rule</h1>
      <Card>
        <form
          className="grid gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            create.mutate()
          }}
        >
          <Field label="Name">
            <Input value={name} onChange={(e) => setName(e.target.value)} required />
          </Field>
          <FingerprintConditionsEditor conditions={conditions} onChange={setConditions} />
          <Field label="Fingerprint">
            <Input
              value={parts}
              onChange={(e) => setParts(e.target.value)}
              placeholder="db-down or {{ default }}, {{ tags.region }}"
              required
            />
          </Field>
          <p className="text-xs text-muted-foreground">
            Comma-separated parts. Variables: {'{{ default }}'}, {'{{ type }}'}, {'{{ culprit }}'}, {'{{ transaction }}'},{' '}
            {'{{ tags.key }}'}.
          </p>
          <Field label="Title">
            <Input value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Optional title on first create" />
          </Field>
          {create.error ? <p className="text-sm text-destructive">{create.error.message}</p> : null}
          <div className="flex gap-2">
            <Button type="button" variant="outline" onClick={() => navigate({ to: '/settings/grouping' })}>
              Cancel
            </Button>
            <Button type="submit" disabled={create.isPending}>
              Add
            </Button>
          </div>
        </form>
      </Card>
    </div>
  )
}

function splitParts(s: string) {
  return s
    .split(',')
    .map((p) => p.trim())
    .filter(Boolean)
}

export { splitParts }
