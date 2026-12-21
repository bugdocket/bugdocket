import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { Field } from '@/components/Field'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'

export function RewriteRuleNewPage() {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const [name, setName] = useState('')
  const [pattern, setPattern] = useState('')
  const [replacement, setReplacement] = useState('')
  const create = useMutation({
    mutationFn: () => api.createGroupingRewriteRule({ name, pattern, replacement, enabled: true }),
    onSuccess: (rule) => {
      qc.invalidateQueries({ queryKey: ['grouping-rewrite-rules'] })
      navigate({ to: '/settings/grouping/rewrite/$id', params: { id: rule.id } })
    },
  })

  return (
    <div>
      <SettingsBreadcrumb crumbs={[{ label: 'Grouping', to: '/settings/grouping' }, { label: 'New rewrite rule' }]} />
      <h1 className="mb-6 text-xl font-semibold tracking-tight">New rewrite rule</h1>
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
          <Field label="Pattern">
            <Input
              value={pattern}
              onChange={(e) => setPattern(e.target.value)}
              placeholder="booking <hex>"
              required
            />
          </Field>
          <p className="text-xs text-muted-foreground">
            Matched against the message after built-in normalisation, so a hash is already {'<hex>'}.
          </p>
          <Field label="Replacement">
            <Input value={replacement} onChange={(e) => setReplacement(e.target.value)} />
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
