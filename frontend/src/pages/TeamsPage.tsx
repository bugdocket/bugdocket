import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Archive, Pencil, Plus } from 'lucide-react'
import { useState } from 'react'
import { CardList, ListRow } from '@/components/CardList'
import { Field } from '@/components/Field'
import { ActionsMenu, PageToolbar } from '@/components/PageToolbar'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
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
import { api, type Team } from '@/lib/api'

export function TeamsPage() {
  const teams = useQuery({ queryKey: ['teams'], queryFn: api.teams })
  const [addOpen, setAddOpen] = useState(false)

  return (
    <>
      <SettingsBreadcrumb crumbs={[{ label: 'Teams' }]} />
      <PageToolbar
        title="Teams"
        description="Squads that own projects."
        actions={
          <DropdownMenuItem onSelect={() => setAddOpen(true)}>
            <Plus />
            Add team
          </DropdownMenuItem>
        }
      />
      <CardList
        rows={teams.data}
        loading={teams.isLoading}
        empty="No teams yet."
        rowKey={(t) => t.id}
        render={(t) => <TeamRow team={t} />}
      />
      <AddTeamDialog open={addOpen} onOpenChange={setAddOpen} />
    </>
  )
}

function TeamRow({ team }: { team: Team }) {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const archive = useMutation({
    mutationFn: () => api.archiveTeam(team.id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['teams'] })
      qc.invalidateQueries({ queryKey: ['projects'] })
    },
  })

  function open() {
    navigate({ to: '/settings/teams/$id', params: { id: team.id } })
  }

  return (
    <ListRow
      label={team.name}
      onOpen={open}
      actions={
        <ActionsMenu icon label={`${team.name} actions`}>
          <DropdownMenuItem onSelect={open}>
            <Pencil />
            Edit
          </DropdownMenuItem>
          <DropdownMenuItem
            variant="destructive"
            disabled={archive.isPending}
            onSelect={() => {
              if (
                confirm(
                  `Archive ${team.name}? Its projects will be archived, issues stay unassigned, and routing rules that target those projects will be disabled.`,
                )
              )
                archive.mutate()
            }}
          >
            <Archive />
            Archive
          </DropdownMenuItem>
        </ActionsMenu>
      }
    >
      <span className="min-w-0 flex-1">
        <span className="block truncate text-sm font-medium">{team.name}</span>
        <span className="block truncate text-xs text-muted-foreground">
          {team.member_count} {team.member_count === 1 ? 'member' : 'members'}
        </span>
      </span>
      <span className="whitespace-nowrap text-right text-xs tabular-nums text-muted-foreground">
        {team.project_count} {team.project_count === 1 ? 'project' : 'projects'}
      </span>
    </ListRow>
  )
}

function AddTeamDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
  const qc = useQueryClient()
  const [name, setName] = useState('')
  const create = useMutation({
    mutationFn: () => api.createTeam(name),
    onSuccess: () => {
      setName('')
      qc.invalidateQueries({ queryKey: ['teams'] })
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
            <DialogTitle>Add team</DialogTitle>
          </DialogHeader>
          <Field label="Name">
            <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="Platform" required />
          </Field>
          {create.error ? <p className="text-sm text-destructive">{create.error.message}</p> : null}
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              Cancel
            </Button>
            <Button type="submit" disabled={create.isPending || !name.trim()}>
              Add
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
