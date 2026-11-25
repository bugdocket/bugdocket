import { useQuery } from '@tanstack/react-query'
import { SelectBox } from '@/components/Field'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { api, type RuleCondition } from '@/lib/api'

export function emptyCond(): RuleCondition {
  return { field: 'environment', value: 'production', op: 'eq' }
}

export function ConditionsEditor({
  conditions,
  onChange,
}: {
  conditions: RuleCondition[]
  onChange: (c: RuleCondition[]) => void
}) {
  const keys = useQuery({ queryKey: ['ingest-keys'], queryFn: api.ingestKeys })

  function set(i: number, patch: Partial<RuleCondition>) {
    onChange(conditions.map((c, j) => (j === i ? { ...c, ...patch } : c)))
  }

  return (
    <div className="grid gap-2">
      <p className="text-sm font-medium">If all of these match</p>
      {conditions.map((c, i) => (
        <div key={i} className="flex flex-wrap items-center gap-2">
          <SelectBox
            aria-label="Condition field"
            className="w-36"
            value={c.field}
            onValueChange={(v) => set(i, { field: v as RuleCondition['field'], key: '', value: '' })}
            options={[
              { value: 'environment', label: 'environment' },
              { value: 'tag', label: 'tag' },
              { value: 'ingest_key_id', label: 'ingest key' },
            ]}
          />
          {c.field === 'tag' ? (
            <Input className="w-28" placeholder="key" value={c.key ?? ''} onChange={(e) => set(i, { key: e.target.value })} />
          ) : null}
          {c.field === 'ingest_key_id' ? (
            <SelectBox
              aria-label="Ingest key"
              className="w-44"
              value={c.value}
              onValueChange={(v) => set(i, { value: v })}
              placeholder="Choose key"
              options={[
                { value: '', label: 'Choose key' },
                ...(keys.data ?? []).map((k) => ({ value: k.id, label: k.name })),
              ]}
            />
          ) : (
            <Input
              className="w-36"
              placeholder="value"
              value={c.value}
              onChange={(e) => set(i, { value: e.target.value })}
            />
          )}
          <Button type="button" size="sm" variant="ghost" onClick={() => onChange(conditions.filter((_, j) => j !== i))}>
            Remove
          </Button>
        </div>
      ))}
      <Button type="button" size="sm" variant="outline" className="w-fit" onClick={() => onChange([...conditions, emptyCond()])}>
        Add condition
      </Button>
    </div>
  )
}

export function conditionSummary(conditions: RuleCondition[] | undefined) {
  if (!conditions?.length) return '—'
  return conditions
    .map((c) => {
      if (c.field === 'tag') return `tag ${c.key}=${c.value}`
      return `${c.field}=${c.value}`
    })
    .join(' · ')
}
