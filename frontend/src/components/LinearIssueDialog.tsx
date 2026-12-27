import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Field, SelectBox } from '@/components/Field'
import { MarkdownEditor } from '@/components/MarkdownEditor'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { api, type Issue } from '@/lib/api'

export function LinearIssueDialog({
  issue,
  open,
  onOpenChange,
}: {
  issue: Issue
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const qc = useQueryClient()
  const draft = useQuery({
    queryKey: ['issue-linear', issue.public_id],
    queryFn: () => api.issueLinear(issue.public_id),
    enabled: open,
  })
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [projectId, setProjectId] = useState('')

  useEffect(() => {
    if (!draft.data) return
    setTitle(draft.data.title)
    setDescription(draft.data.description_markdown)
    const mapped = draft.data.mapped_project_id ?? ''
    const known = draft.data.projects.some((p) => p.id === mapped)
    setProjectId(known ? mapped : '')
  }, [draft.data])

  const create = useMutation({
    mutationFn: () =>
      api.createLinearIssue(issue.public_id, {
        title,
        description,
        linear_project_id: projectId,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['issue'] })
      qc.invalidateQueries({ queryKey: ['issues'] })
      onOpenChange(false)
    },
  })

  const projects = draft.data?.projects ?? []
  const mapped = draft.data?.mapped_project_id
  const mappedName = projects.find((p) => p.id === mapped)?.name
  const stale = Boolean(draft.data && !draft.data.can_create && draft.data.reason?.includes('not on'))
  const teamName = draft.data?.team?.name ?? ''

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Create Linear issue</DialogTitle>
          <DialogDescription>
            Filed as the Linear user who owns the API key. After filing, owner and done stay in sync. People match by
            email.
          </DialogDescription>
        </DialogHeader>
        {draft.isLoading ? <p className="text-sm text-muted-foreground">Loading…</p> : null}
        {draft.error ? <p className="text-sm text-destructive">{draft.error.message}</p> : null}
        {draft.data ? (
          <form
            className="grid gap-3"
            onSubmit={(e) => {
              e.preventDefault()
              create.mutate()
            }}
          >
            <Field label="Title">
              <Input value={title} onChange={(e) => setTitle(e.target.value)} required />
            </Field>
            <Field label="Description">
              <MarkdownEditor value={description} onChange={setDescription} />
            </Field>
            <Field label="Linear project">
              <SelectBox
                aria-label="Linear project"
                value={projectId}
                onValueChange={setProjectId}
                placeholder="Select a project"
                options={[
                  { value: '', label: 'Select a project' },
                  ...projects.map((p) => ({ value: p.id, label: p.name })),
                ]}
              />
              {stale ? (
                <p className="text-xs text-muted-foreground">
                  The saved Linear project is not on {teamName || 'this Linear team'}. Pick one for this ticket. The
                  mapping is left unchanged.
                </p>
              ) : (
                <p className="text-xs text-muted-foreground">
                  This ticket only. The project mapping stays {mappedName ?? 'as it was'}.
                </p>
              )}
            </Field>
            <dl className="grid grid-cols-[8rem_1fr] gap-y-1 text-sm">
              <dt className="text-muted-foreground">Linear team</dt>
              <dd>{teamName || '—'}</dd>
              <dt className="text-muted-foreground">Priority</dt>
              <dd>{draft.data.priority_label}</dd>
              <dt className="text-muted-foreground">Status</dt>
              <dd>{draft.data.status_label}</dd>
            </dl>
            {create.error ? <p className="text-sm text-destructive">{create.error.message}</p> : null}
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                Cancel
              </Button>
              <Button type="submit" disabled={create.isPending || !title.trim() || !projectId}>
                {create.isPending ? 'Creating…' : 'Create issue'}
              </Button>
            </DialogFooter>
          </form>
        ) : null}
      </DialogContent>
    </Dialog>
  )
}
