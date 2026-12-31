import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Ban, CircleCheck, Pencil, UserPlus } from 'lucide-react'
import { CardList, ListRow } from '@/components/CardList'
import { ActionsMenu, PageToolbar } from '@/components/PageToolbar'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Badge } from '@/components/ui/badge'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { UserAvatar } from '@/components/UserAvatar'
import { api, type Invite, type UserAdmin } from '@/lib/api'
import { errorMessage } from '@/lib/errors'

export function PeoplePage() {
  const navigate = useNavigate()
  const users = useQuery({ queryKey: ['users'], queryFn: api.users })
  const people = (users.data ?? []).filter((u): u is UserAdmin => 'role' in u)
  const invites = useQuery({ queryKey: ['invites'], queryFn: api.invites })

  return (
    <>
      <SettingsBreadcrumb crumbs={[{ label: 'People' }]} />
      <PageToolbar
        title="People"
        description="Invite members, assign teams, and set roles."
        actions={
          <DropdownMenuItem onSelect={() => navigate({ to: '/settings/people/new' })}>
            <UserPlus />
            Invite person
          </DropdownMenuItem>
        }
      />
      <CardList
        rows={people}
        loading={users.isLoading}
        error={users.error}
        empty="No people yet."
        rowKey={(u) => u.id}
        render={(u) => <PersonRow user={u} />}
      />
      {invites.data && invites.data.length > 0 ? (
        <div className="mt-8">
          <h2 className="mb-3 text-sm font-medium">Pending invites</h2>
          <CardList
            rows={invites.data}
            error={invites.error}
            empty="No pending invites."
            rowKey={(inv) => inv.id}
            render={(inv) => <InviteRow invite={inv} />}
          />
        </div>
      ) : null}
    </>
  )
}

function PersonRow({ user }: { user: UserAdmin }) {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const disable = useMutation({
    mutationFn: () => api.updateUser(user.id, { disabled: !user.disabled }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['users'] }),
  })

  function open() {
    navigate({ to: '/settings/people/$id', params: { id: user.id } })
  }

  return (
    <ListRow
      label={user.email}
      onOpen={open}
      actions={
        <ActionsMenu icon label={`${user.email} actions`}>
          <DropdownMenuItem onSelect={open}>
            <Pencil />
            Edit
          </DropdownMenuItem>
          <DropdownMenuItem disabled={disable.isPending} onSelect={() => disable.mutate()}>
            {user.disabled ? <CircleCheck /> : <Ban />}
            {user.disabled ? 'Enable' : 'Disable'}
          </DropdownMenuItem>
        </ActionsMenu>
      }
    >
      <UserAvatar
        name={user.name}
        email={user.email}
        hasAvatar={user.has_avatar}
        src={`/api/users/${user.id}/avatar`}
        tone="page"
        className="size-7 text-[10px]"
      />
      <span className="min-w-0 flex-1">
        <span className="flex min-w-0 items-center gap-1.5">
          <span className="truncate text-sm font-medium">{user.name.trim() || user.email}</span>
          {user.disabled ? <Badge>disabled</Badge> : null}
        </span>
        <span className="block truncate text-xs text-muted-foreground">
          {[user.name.trim() ? user.email : null, user.role, user.team_names.join(', ') || null]
            .filter(Boolean)
            .join(' · ')}
        </span>
        {disable.error ? (
          <span className="block text-xs text-destructive">
            {errorMessage(disable.error, 'Could not update this person. Try again.')}
          </span>
        ) : null}
      </span>
    </ListRow>
  )
}

function InviteRow({ invite }: { invite: Invite }) {
  const qc = useQueryClient()
  const revoke = useMutation({
    mutationFn: () => api.revokeInvite(invite.id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['invites'] }),
  })

  return (
    <ListRow
      label={invite.email}
      actions={
        <ActionsMenu icon label={`${invite.email} invite actions`}>
          <DropdownMenuItem disabled={revoke.isPending} onSelect={() => revoke.mutate()}>
            <Ban />
            Revoke
          </DropdownMenuItem>
        </ActionsMenu>
      }
    >
      <span className="min-w-0 flex-1">
        <span className="block truncate text-sm font-medium">{invite.email}</span>
        <span className="block truncate text-xs text-muted-foreground">
          {invite.role} · expires {new Date(invite.expires_at).toLocaleDateString()}
        </span>
        {revoke.error ? (
          <span className="block text-xs text-destructive">
            {errorMessage(revoke.error, 'Could not revoke this invite. Try again.')}
          </span>
        ) : null}
      </span>
    </ListRow>
  )
}
