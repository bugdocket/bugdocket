import { useQuery } from '@tanstack/react-query'
import { Link, useRouterState } from '@tanstack/react-router'
import { Activity, Bug, FolderKanban, LayoutDashboard, Settings } from 'lucide-react'
import { BrandMark } from '@/components/BrandMark'
import { UserMenu } from '@/components/UserMenu'
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarMenuSub,
  SidebarMenuSubButton,
  SidebarMenuSubItem,
} from '@/components/ui/sidebar'
import { api, type User } from '@/lib/api'
import { cn } from '@/lib/utils'

const PROJECT_LIMIT = 10

export function AppSidebar({
  role,
  user,
  avatarRev,
  version,
}: {
  role?: string
  user?: User
  avatarRev?: number
  version?: string
}) {
  const pathname = useRouterState({ select: (s) => s.location.pathname })
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const listed = projects.data?.slice(0, PROJECT_LIMIT) ?? []
  const currentKey = pathname.startsWith('/projects/') ? pathname.slice('/projects/'.length).split('/')[0] : ''
  const dashboardActive = pathname === '/dashboard'
  const issuesActive = pathname === '/issues' || pathname.startsWith('/issues/')
  const eventsActive = pathname === '/events' || pathname.startsWith('/events/')
  const projectsSectionActive = pathname === '/projects' || pathname.startsWith('/projects/')
  const settingsActive = pathname.startsWith('/settings')

  return (
    <Sidebar collapsible="icon" className="dark:border-transparent">
      <SidebarHeader>
        <Link
          to="/dashboard"
          aria-label="bugdocket"
          className="flex items-center gap-1.5 rounded-md px-1.5 py-1 text-sidebar-foreground group-data-[collapsible=icon]:px-0"
        >
          <BrandMark />
          <span className="truncate text-[22px] leading-7 font-semibold tracking-tight group-data-[collapsible=icon]:hidden">
            bugdocket
          </span>
        </Link>
      </SidebarHeader>
      <SidebarContent>
        <SidebarGroup>
          <SidebarGroupContent>
            <SidebarMenu>
              <SidebarMenuItem>
                <SidebarMenuButton asChild isActive={dashboardActive} tooltip="Dashboard">
                  <Link to="/dashboard">
                    <LayoutDashboard />
                    <span>Dashboard</span>
                  </Link>
                </SidebarMenuButton>
              </SidebarMenuItem>
              <SidebarMenuItem>
                <SidebarMenuButton asChild isActive={projectsSectionActive && !currentKey} tooltip="Projects">
                  <Link to="/projects" activeOptions={{ exact: true }}>
                    <FolderKanban />
                    <span>Projects</span>
                  </Link>
                </SidebarMenuButton>
                <SidebarMenuSub>
                  {listed.map((p) => (
                    <SidebarMenuSubItem key={p.id}>
                      <SidebarMenuSubButton asChild isActive={p.key === currentKey}>
                        <Link to="/projects/$key" params={{ key: p.key }} activeOptions={{ exact: true }}>
                          <span className="shrink-0 font-mono">{p.key}</span>
                          <span className="min-w-0 flex-1 truncate text-sidebar-foreground/65">{p.name}</span>
                          <span
                            className={cn(
                              'ml-auto shrink-0 tabular-nums text-xs',
                              p.open_count > 0 ? 'font-medium text-accent' : 'text-sidebar-foreground/50',
                            )}
                            aria-label={`${p.open_count} open`}
                          >
                            {p.open_count}
                          </span>
                        </Link>
                      </SidebarMenuSubButton>
                    </SidebarMenuSubItem>
                  ))}
                  {(projects.data?.length ?? 0) > PROJECT_LIMIT ? (
                    <SidebarMenuSubItem>
                      <SidebarMenuSubButton asChild isActive={pathname === '/projects'}>
                        <Link to="/projects" activeOptions={{ exact: true }}>
                          More
                        </Link>
                      </SidebarMenuSubButton>
                    </SidebarMenuSubItem>
                  ) : null}
                </SidebarMenuSub>
              </SidebarMenuItem>
              <SidebarMenuItem>
                <SidebarMenuButton asChild isActive={issuesActive} tooltip="Issues">
                  <Link to="/issues" activeOptions={{ exact: true }}>
                    <Bug />
                    <span>Issues</span>
                  </Link>
                </SidebarMenuButton>
              </SidebarMenuItem>
              <SidebarMenuItem>
                <SidebarMenuButton asChild isActive={eventsActive} tooltip="Events">
                  <Link to="/events" activeOptions={{ exact: true }}>
                    <Activity />
                    <span>Events</span>
                  </Link>
                </SidebarMenuButton>
              </SidebarMenuItem>
              {role === 'owner' ? (
                <SidebarMenuItem>
                  <SidebarMenuButton asChild isActive={settingsActive} tooltip="Settings">
                    <Link to="/settings" activeOptions={{ exact: true }}>
                      <Settings />
                      <span>Settings</span>
                    </Link>
                  </SidebarMenuButton>
                </SidebarMenuItem>
              ) : null}
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
      </SidebarContent>
      {user?.email ? (
        <SidebarFooter>
          <UserMenu email={user.email} name={user.name} hasAvatar={user.has_avatar} avatarRev={avatarRev} version={version} />
        </SidebarFooter>
      ) : null}
    </Sidebar>
  )
}
