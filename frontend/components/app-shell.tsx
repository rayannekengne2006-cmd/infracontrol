'use client'

import { useEffect, useState, type ReactNode } from 'react'
import Link from 'next/link'
import { usePathname, useRouter } from 'next/navigation'
import { AppHeader } from '@/components/app-header'
import { AppSidebar } from '@/components/app-sidebar'
import { adminSessionExpiredEvent, getStoredAdminToken } from '@/lib/admin-session'

export function AppShell({ children }: { children: ReactNode }) {
  const pathname = usePathname()
  const router = useRouter()
  const [authenticated, setAuthenticated] = useState(false)

  useEffect(() => {
    if (pathname === '/connexion') {
      setAuthenticated(false)
      return
    }

    if (!getStoredAdminToken()) {
      setAuthenticated(false)
      router.replace('/connexion')
      return
    }
    setAuthenticated(true)
  }, [pathname, router])

  useEffect(() => {
    function handleExpiredSession() {
      setAuthenticated(false)
      router.replace('/connexion')
    }

    window.addEventListener(adminSessionExpiredEvent, handleExpiredSession)
    return () => window.removeEventListener(adminSessionExpiredEvent, handleExpiredSession)
  }, [router])

  if (pathname === '/connexion') {
    return <>{children}</>
  }

  if (!authenticated) {
    return (
      <main className="flex min-h-dvh flex-col items-center justify-center gap-3 text-sm text-muted-foreground">
        <p>Vérification de la session…</p>
        <Link href="/connexion" className="text-primary underline underline-offset-4">
          Ouvrir la page de connexion
        </Link>
      </main>
    )
  }

  return (
    <div className="flex min-h-dvh">
      <AppSidebar />
      <div className="flex min-w-0 flex-1 flex-col">
        <AppHeader />
        <main className="flex-1 px-4 py-6 md:px-8">{children}</main>
      </div>
    </div>
  )
}
