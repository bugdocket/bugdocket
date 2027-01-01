import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate } from '@tanstack/react-router'
import { ChevronUp, Info, LogOut, Monitor, Moon, Settings, Sun } from 'lucide-react'
import { useEffect, useState } from 'react'
import { BrandMark } from '@/components/BrandMark'
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog'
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
import { errorMessage } from '@/lib/errors'
import { cn } from '@/lib/utils'

export function UserMenu({
  email,
  name,
  hasAvatar,
  avatarRev,
  version,
}: {
  email: string
  name?: string
  hasAvatar?: boolean
  avatarRev?: number
  version?: string
}) {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const { state, isMobile } = useSidebar()
  const collapsed = state === 'collapsed' && !isMobile
  const [theme, setThemeState] = useState<Theme>(() => getStoredTheme())
  const [aboutOpen, setAboutOpen] = useState(false)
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
    <>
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
          <DropdownMenuItem onSelect={() => setAboutOpen(true)}>
            <Info className="size-3.5" />
            About
          </DropdownMenuItem>
          <DropdownMenuItem onSelect={() => logout.mutate()} disabled={logout.isPending}>
            <LogOut className="size-3.5" />
            Sign out
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      {logout.error ? (
        <p className="px-2 text-xs text-destructive">
          {errorMessage(logout.error, 'Could not sign out. Try again.')}
        </p>
      ) : null}
      <Dialog open={aboutOpen} onOpenChange={setAboutOpen}>
        <DialogContent>
          <div className="flex flex-col items-center gap-2 py-2 text-center">
            <BrandMark tone="page" />
            <DialogTitle className="text-xl font-semibold tracking-tight">bugdocket</DialogTitle>
            {version ? <DialogDescription>{version}</DialogDescription> : null}
          </div>
        </DialogContent>
      </Dialog>
    </>
  )
}
