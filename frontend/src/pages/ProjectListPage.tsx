import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Archive, Pencil, Plus } from 'lucide-react'
import { useState } from 'react'
import { Field, SelectBox } from '@/components/Field'
import { ActionsMenu, PageToolbar } from '@/components/PageToolbar'
import { Shell } from '@/components/Shell'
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
import { api, type Project } from '@/lib/api'
import { errorMessage } from '@/lib/errors'
import { cn } from '@/lib/utils'

const PAGE_SIZE = 25

export function ProjectListPage() {
  const boot = useQuery({ queryKey: ['bootstrap'], queryFn: api.bootstrap })
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const owner = boot.data?.user?.role === 'owner'
  const [addOpen, setAddOpen] = useState(false)

  return (
    <Shell>
      <PageToolbar
        title="Projects"
        description="Matching issues land here. Click a project to see its issues."
        actions={
          owner ? (
            <DropdownMenuItem onSelect={() => setAddOpen(true)}>
              <Plus />
              Add project
            </DropdownMenuItem>
          ) : undefined
        }
      />
      <ProjectList rows={projects.data} loading={projects.isLoading} error={projects.error} owner={!!owner} />
      {owner ? <AddProjectDialog open={addOpen} onOpenChange={setAddOpen} /> : null}
    </Shell>
  )
}

function ProjectList({
  rows,
  loading,
  error,
  owner,
}: {
  rows?: Project[]
  loading?: boolean
  error?: unknown
  owner: boolean
}) {
  const [page, setPage] = useState(0)
  const all = rows ?? []
  const total = all.length
  const pageCount = Math.max(1, Math.ceil(total / PAGE_SIZE))
  const safePage = Math.min(page, pageCount - 1)
  const slice = all.slice(safePage * PAGE_SIZE, (safePage + 1) * PAGE_SIZE)

  if (loading) return <p className="text-sm text-muted-foreground">Loading…</p>
  if (error && !total) {
    return <p className="text-sm text-destructive">{errorMessage(error, 'Could not load this list. Try again.')}</p>
  }
  if (!total) return <p className="text-sm text-muted-foreground">No projects yet.</p>

  const from = safePage * PAGE_SIZE + 1
  const to = Math.min((safePage + 1) * PAGE_SIZE, total)

  return (
    <div className="grid gap-3">
      <div className="min-w-0 overflow-hidden rounded-lg border border-border bg-card">
        {slice.map((project) => (
          <ProjectRow key={project.id} project={project} owner={owner} />
        ))}
      </div>
      <div className="flex items-center justify-between gap-3">
        <p className="text-sm text-muted-foreground">
          {from}–{to} of {total}
        </p>
        {pageCount > 1 ? (
          <div className="flex gap-1">
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={safePage === 0}
              onClick={() => setPage(safePage - 1)}
            >
              Previous
            </Button>
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={safePage >= pageCount - 1}
              onClick={() => setPage(safePage + 1)}
            >
              Next
            </Button>
          </div>
        ) : null}
      </div>
    </div>
  )
}

function ProjectRow({ project, owner }: { project: Project; owner: boolean }) {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const archive = useMutation({
    mutationFn: () => api.archiveProject(project.id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['projects'] }),
  })

  function openIssues() {
    navigate({ to: '/projects/$key', params: { key: project.key } })
  }

  return (
    <div className="flex items-center gap-3 border-b border-border px-3 py-2 last:border-b-0 hover:bg-muted/50">
      <button
        type="button"
        aria-label={`${project.key} ${project.name}`}
        onClick={openIssues}
        className="grid min-w-0 flex-1 cursor-pointer grid-cols-[4.5rem_minmax(0,1fr)_auto] items-center gap-3 text-left focus-visible:bg-navy-wash focus-visible:outline-none"
      >
        <span className="font-mono text-xs text-primary">{project.key}</span>
        <span className="min-w-0">
          <span className="flex min-w-0 items-center gap-1.5">
            <span className="truncate text-sm font-medium">{project.name}</span>
            {project.is_default ? <Badge>default</Badge> : null}
          </span>
          <span className="block truncate text-xs text-muted-foreground">{project.team_name}</span>
        </span>
        <span className="whitespace-nowrap text-right text-xs tabular-nums">
          <span className={cn(project.open_count > 0 ? 'font-medium text-accent' : 'text-muted-foreground')}>
            {project.open_count}
          </span>
          <span className="text-muted-foreground"> open</span>
        </span>
      </button>
      <ActionsMenu icon label={`${project.key} actions`}>
        <DropdownMenuItem
          onSelect={() => navigate({ to: '/projects/$key/detail', params: { key: project.key } })}
        >
          <Pencil />
          Edit
        </DropdownMenuItem>
        <DropdownMenuItem
          variant="destructive"
          disabled={!owner || archive.isPending || project.is_default}
          onSelect={() => {
            if (
              confirm(
                `Archive ${project.key}? Its issues stay and become unassigned. Routing rules that send events here will be disabled.`,
              )
            )
              archive.mutate()
          }}
        >
          <Archive />
          Archive
        </DropdownMenuItem>
      </ActionsMenu>
    </div>
  )
}

function AddProjectDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
  const qc = useQueryClient()
  const teams = useQuery({ queryKey: ['teams'], queryFn: api.teams, enabled: open })
  const [name, setName] = useState('')
  const [key, setKey] = useState('')
  const [teamID, setTeamID] = useState('')
  const create = useMutation({
    mutationFn: () => api.createProject({ name, key, team_id: teamID || teams.data?.[0]?.id || '' }),
    onSuccess: () => {
      setName('')
      setKey('')
      qc.invalidateQueries({ queryKey: ['projects'] })
      onOpenChange(false)
    },
  })

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <form
          className="grid gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            create.mutate()
          }}
        >
          <DialogHeader>
            <DialogTitle>Add project</DialogTitle>
          </DialogHeader>
          <Field label="Name">
            <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="Payments" required />
          </Field>
          <Field label="Key">
            <Input
              value={key}
              onChange={(e) => setKey(e.target.value.toUpperCase())}
              placeholder="PAY"
              required
              maxLength={6}
            />
          </Field>
          <Field label="Team">
            <SelectBox
              value={teamID}
              onValueChange={setTeamID}
              options={[
                { value: '', label: 'First team' },
                ...(teams.data ?? []).map((t) => ({ value: t.id, label: t.name })),
              ]}
            />
          </Field>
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
