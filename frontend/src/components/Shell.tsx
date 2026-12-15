import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { AppSidebar } from '@/components/AppSidebar'
import { BrandMark } from '@/components/BrandMark'
import { SidebarInset, SidebarProvider, SidebarTrigger } from '@/components/ui/sidebar'
import { TooltipProvider } from '@/components/ui/tooltip'
import { api } from '@/lib/api'

export function Shell({ children }: { children: ReactNode }) {
  const boot = useQuery({ queryKey: ['bootstrap'], queryFn: api.bootstrap })

  return (
    <TooltipProvider>
      <SidebarProvider className="min-h-svh">
        <AppSidebar
          role={boot.data?.user?.role}
          user={boot.data?.user ?? undefined}
          avatarRev={boot.dataUpdatedAt}
          version={boot.data?.version}
        />
        <SidebarInset className="min-w-0 overflow-auto">
          <div className="flex h-12 items-center gap-2 border-b border-border px-3 md:hidden">
            <SidebarTrigger />
            <Link to="/dashboard" className="flex min-w-0 items-center gap-1.5 text-primary dark:text-foreground">
              <BrandMark tone="page" />
              <span className="truncate text-[22px] leading-7 font-semibold tracking-tight">bugdocket</span>
            </Link>
          </div>
          <div className="min-w-0 p-6">{children}</div>
        </SidebarInset>
      </SidebarProvider>
    </TooltipProvider>
  )
}
