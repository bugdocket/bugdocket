import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Archive, Pencil, Plus } from 'lucide-react'
import { CardList, ListRow } from '@/components/CardList'
import { ActionsMenu, PageToolbar } from '@/components/PageToolbar'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { api, type Team } from '@/lib/api'

export function TeamsPage() {
  const navigate = useNavigate()
  const teams = useQuery({ queryKey: ['teams'], queryFn: api.teams })

  return (
    <>
      <SettingsBreadcrumb crumbs={[{ label: 'Teams' }]} />
      <PageToolbar
        title="Teams"
        description="Squads that own projects."
        actions={
          <DropdownMenuItem onSelect={() => navigate({ to: '/settings/teams/new' })}>
            <Plus />
            Add team
          </DropdownMenuItem>
        }
      />
      <CardList
        rows={teams.data}
        loading={teams.isLoading}
        error={teams.error}
        empty="No teams yet."
        rowKey={(t) => t.id}
        render={(t) => <TeamRow team={t} />}
      />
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
