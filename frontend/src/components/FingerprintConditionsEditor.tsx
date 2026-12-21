import { SelectBox } from '@/components/Field'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import type { GroupingFingerprintCondition } from '@/lib/api'

export function emptyFingerprintCond(): GroupingFingerprintCondition {
  return { field: 'exception_type', value: '' }
}

export function FingerprintConditionsEditor({
  conditions,
  onChange,
}: {
  conditions: GroupingFingerprintCondition[]
  onChange: (c: GroupingFingerprintCondition[]) => void
}) {
  function set(i: number, patch: Partial<GroupingFingerprintCondition>) {
    onChange(conditions.map((c, j) => (j === i ? { ...c, ...patch } : c)))
  }

  return (
    <div className="grid gap-2">
      <p className="text-sm font-medium">If all of these match</p>
      <p className="text-xs text-muted-foreground">
        Globs match the raw field. A message glob sees the original message, not the normalised form.
      </p>
      {conditions.map((c, i) => (
        <div key={i} className="flex flex-wrap items-center gap-2">
          <SelectBox
            aria-label="Condition field"
            className="w-40"
            value={c.field}
            onValueChange={(v) => set(i, { field: v as GroupingFingerprintCondition['field'], key: '', value: '' })}
            options={[
              { value: 'exception_type', label: 'exception type' },
              { value: 'message', label: 'message' },
              { value: 'culprit', label: 'culprit' },
              { value: 'tag', label: 'tag' },
            ]}
          />
          {c.field === 'tag' ? (
            <Input
              className="w-28"
              placeholder="key"
              value={c.key ?? ''}
              onChange={(e) => set(i, { key: e.target.value })}
            />
          ) : null}
          <Input
            className="w-44"
            placeholder="glob"
            value={c.value}
            onChange={(e) => set(i, { value: e.target.value })}
          />
          <Button type="button" size="sm" variant="ghost" onClick={() => onChange(conditions.filter((_, j) => j !== i))}>
            Remove
          </Button>
        </div>
      ))}
      <Button
        type="button"
        size="sm"
        variant="outline"
        className="w-fit"
        onClick={() => onChange([...conditions, emptyFingerprintCond()])}
      >
        Add condition
      </Button>
    </div>
  )
}

export function fingerprintConditionSummary(conditions: GroupingFingerprintCondition[] | undefined) {
  if (!conditions?.length) return '—'
  return conditions
    .map((c) => {
      if (c.field === 'tag') return `tag ${c.key}=${c.value}`
      return `${c.field}=${c.value}`
    })
    .join(' · ')
}
