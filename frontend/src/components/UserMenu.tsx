import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate } from '@tanstack/react-router'
import { ChevronUp, LogOut, Monitor, Moon, Settings, Sun } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useSidebar } from '@/components/ui/sidebar'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { UserAvatar } from '@/components/UserAvatar'
import { applyTheme, getStoredTheme, setTheme, type Theme } from '@/lib/theme'
import { api } from '@/lib/api'
import { cn } from '@/lib/utils'

export function UserMenu({
  email,
  name,
  hasAvatar,
  avatarRev,
}: {
  email: string
  name?: string
  hasAvatar?: boolean
  avatarRev?: number
}) {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const { state, isMobile } = useSidebar()
  const collapsed = state === 'collapsed' && !isMobile
  const [theme, setThemeState] = useState<Theme>(() => getStoredTheme())
  const label = name?.trim() || email

  const logout = useMutation({
    mutationFn: api.logout,
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ['bootstrap'] })
      navigate({ to: '/login' })
    },
  })

  useEffect(() => {
    applyTheme(theme)
  }, [theme])

  function chooseTheme(next: string) {
    const value = next as Theme
    setTheme(value)
    setThemeState(value)
  }

  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        className={cn(
          'flex items-center gap-2 rounded-md text-sm text-sidebar-foreground outline-none hover:bg-sidebar-accent hover:text-sidebar-accent-foreground',
          collapsed ? 'size-8 shrink-0 justify-center p-0' : 'h-8 w-full px-2',
        )}
      >
        <UserAvatar name={name} email={email} hasAvatar={hasAvatar} rev={avatarRev} className="size-7" />
        {collapsed ? null : (
          <>
            <span className="min-w-0 flex-1 truncate text-left">{label}</span>
            <ChevronUp className="size-3.5 shrink-0" />
          </>
        )}
      </DropdownMenuTrigger>
      <DropdownMenuContent
        side={collapsed ? 'right' : 'top'}
        align={collapsed ? 'end' : 'end'}
        className="w-52"
      >
        <DropdownMenuItem asChild>
          <Link to="/account">
            <Settings className="size-3.5" />
            Settings
          </Link>
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuLabel>Appearance</DropdownMenuLabel>
        <DropdownMenuRadioGroup value={theme} onValueChange={chooseTheme}>
          <DropdownMenuRadioItem value="system">
            <Monitor className="size-3.5" />
            System
          </DropdownMenuRadioItem>
          <DropdownMenuRadioItem value="light">
            <Sun className="size-3.5" />
            Light
          </DropdownMenuRadioItem>
          <DropdownMenuRadioItem value="dark">
            <Moon className="size-3.5" />
            Dark
          </DropdownMenuRadioItem>
        </DropdownMenuRadioGroup>
        <DropdownMenuSeparator />
        <DropdownMenuItem onSelect={() => logout.mutate()} disabled={logout.isPending}>
          <LogOut className="size-3.5" />
          Sign out
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
