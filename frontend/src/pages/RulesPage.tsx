import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { ChevronDown, ChevronUp, Pencil, Plus, Trash2 } from 'lucide-react'
import { useState } from 'react'
import { CardList, ListRow } from '@/components/CardList'
import { ConditionsEditor, conditionSummary, emptyCond } from '@/components/ConditionsEditor'
import { Field, SelectBox } from '@/components/Field'
import { ActionsMenu, PageToolbar } from '@/components/PageToolbar'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { api, type RoutingRule, type RuleCondition } from '@/lib/api'

export function RulesPage() {
  const qc = useQueryClient()
  const rules = useQuery({ queryKey: ['routing-rules'], queryFn: api.routingRules })
  const [addOpen, setAddOpen] = useState(false)
  const reorder = useMutation({
    mutationFn: (ids: string[]) => api.reorderRoutingRules(ids),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['routing-rules'] }),
  })

  function move(index: number, dir: -1 | 1) {
    if (!rules.data) return
    const next = [...rules.data]
    const j = index + dir
    if (j < 0 || j >= next.length) return
    const tmp = next[index]
    next[index] = next[j]
    next[j] = tmp
    reorder.mutate(next.map((r) => r.id))
  }

  return (
    <>
      <SettingsBreadcrumb crumbs={[{ label: 'Routing' }]} />
      <PageToolbar
        title="Routing"
        description="First matching rule wins. Changes apply to new events only — the same fingerprint can split across two projects after a rule edit. No match → default project, or unassigned if none is set."
        actions={
          <DropdownMenuItem onSelect={() => setAddOpen(true)}>
            <Plus />
            Add rule
          </DropdownMenuItem>
        }
      />
      <CardList
        rows={rules.data}
        loading={rules.isLoading}
        empty="No routing rules."
        rowKey={(r) => r.id}
        render={(r) => {
          const i = rules.data?.findIndex((x) => x.id === r.id) ?? -1
          const total = rules.data?.length ?? 0
          return (
            <RuleRow rule={r} index={i} total={total} onMove={move} moving={reorder.isPending} />
          )
        }}
      />
      <AddRuleDialog open={addOpen} onOpenChange={setAddOpen} />
    </>
  )
}

function RuleRow({
  rule,
  index,
  total,
  onMove,
  moving,
}: {
  rule: RoutingRule
  index: number
  total: number
  onMove: (index: number, dir: -1 | 1) => void
  moving: boolean
}) {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const del = useMutation({
    mutationFn: () => api.deleteRoutingRule(rule.id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['routing-rules'] }),
  })

  function open() {
    navigate({ to: '/settings/rules/$id', params: { id: rule.id } })
  }

  return (
    <ListRow
      label={rule.name}
      onOpen={open}
      actions={
        <>
          <Button
            type="button"
            variant="outline"
            size="sm"
            aria-label={`Move ${rule.name} up`}
            disabled={moving || index <= 0}
            onClick={() => onMove(index, -1)}
          >
            <ChevronUp className="size-3.5" />
            Up
          </Button>
          <Button
            type="button"
            variant="outline"
            size="sm"
            aria-label={`Move ${rule.name} down`}
            disabled={moving || index < 0 || index >= total - 1}
            onClick={() => onMove(index, 1)}
          >
            <ChevronDown className="size-3.5" />
            Down
          </Button>
          <ActionsMenu icon label={`${rule.name} actions`}>
            <DropdownMenuItem onSelect={open}>
              <Pencil />
              Edit
            </DropdownMenuItem>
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
        </>
      }
    >
      <span className="w-7 shrink-0 text-center font-mono text-sm tabular-nums text-muted-foreground">
        {index + 1}
      </span>
      <span className="min-w-0 flex-1">
        <span className="flex min-w-0 items-center gap-1.5">
          <span className="truncate text-sm font-medium">{rule.name}</span>
          {rule.enabled ? null : <Badge>disabled</Badge>}
        </span>
        <span className="block truncate text-xs text-muted-foreground">
          {rule.project_name} · {conditionSummary(rule.conditions?.all)}
        </span>
      </span>
    </ListRow>
  )
}

function AddRuleDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
  const qc = useQueryClient()
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects, enabled: open })
  const [name, setName] = useState('')
  const [projectID, setProjectID] = useState('')
  const [conditions, setConditions] = useState<RuleCondition[]>([emptyCond()])
  const create = useMutation({
    mutationFn: () =>
      api.createRoutingRule({
        name,
        project_id: projectID || projects.data?.[0]?.id || '',
        enabled: true,
        conditions: { all: conditions },
      }),
    onSuccess: () => {
      setName('')
      setProjectID('')
      setConditions([emptyCond()])
      qc.invalidateQueries({ queryKey: ['routing-rules'] })
      onOpenChange(false)
    },
  })

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <form
          className="grid gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            create.mutate()
          }}
        >
          <DialogHeader>
            <DialogTitle>Add rule</DialogTitle>
          </DialogHeader>
          <Field label="Name">
            <Input value={name} onChange={(e) => setName(e.target.value)} required />
          </Field>
          <Field label="Destination project">
            <SelectBox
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
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              Cancel
            </Button>
            <Button type="submit" disabled={create.isPending}>
              Add
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
