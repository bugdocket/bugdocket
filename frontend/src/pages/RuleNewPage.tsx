import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { ConditionsEditor, emptyCond } from '@/components/ConditionsEditor'
import { Field, SelectBox } from '@/components/Field'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { api, type RuleCondition } from '@/lib/api'

export function RuleNewPage() {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const [name, setName] = useState('')
  const [projectID, setProjectID] = useState('')
  const [conditions, setConditions] = useState<RuleCondition[]>([emptyCond()])
  const create = useMutation({
    mutationFn: () =>
      api.createRoutingRule({
        name,
        project_id: projectID,
        enabled: true,
        conditions: { all: conditions },
      }),
    onSuccess: (rule) => {
      qc.invalidateQueries({ queryKey: ['routing-rules'] })
      navigate({ to: '/settings/rules/$id', params: { id: rule.id } })
    },
  })

  return (
    <div>
      <SettingsBreadcrumb crumbs={[{ label: 'Routing', to: '/settings/rules' }, { label: 'New' }]} />
      <h1 className="mb-6 text-xl font-semibold tracking-tight">New</h1>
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
          <Field label="Destination">
            <SelectBox
              aria-label="Destination"
              value={projectID}
              onValueChange={setProjectID}
              placeholder="Choose a project"
              options={[
                { value: '', label: 'Choose a project' },
                ...(projects.data ?? []).map((p) => ({ value: p.id, label: `${p.key} · ${p.name}` })),
              ]}
            />
          </Field>
          <ConditionsEditor conditions={conditions} onChange={setConditions} />
          {create.error ? <p className="text-sm text-destructive">{create.error.message}</p> : null}
          <div className="flex gap-2">
            <Button type="button" variant="outline" onClick={() => navigate({ to: '/settings/rules' })}>
              Cancel
            </Button>
            <Button type="submit" disabled={create.isPending || !projectID}>
              Add
            </Button>
          </div>
        </form>
      </Card>
    </div>
  )
}
