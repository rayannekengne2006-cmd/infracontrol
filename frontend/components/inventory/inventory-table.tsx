'use client'

<<<<<<< HEAD
import { useEffect, useState } from 'react'
import { ChevronLeft, ChevronRight, RefreshCw, Search } from 'lucide-react'
import { AdminLoginForm } from '@/components/admin-login-form'
import { apiURL, clearStoredAdminToken, getStoredAdminToken } from '@/lib/admin-session'

type Machine = {
  id: number
  hostname: string
  os: string
  arch: string
  mac: string
  ipv4: string
  ipv6: string
  created_at: string
}

type MachinesResponse = {
  status: string
  data: Machine[]
  message?: string
}

const pageSize = 50

function formatCreatedAt(value: string) {
  return new Intl.DateTimeFormat('fr-FR', {
    dateStyle: 'short',
    timeStyle: 'short',
  }).format(new Date(value))
}
=======
import { useMemo, useState } from 'react'
import { Search } from 'lucide-react'
import { inventoryDevices, type DeviceStatus } from '@/lib/data'
import { DeviceStatusBadge, UsageBar } from '@/components/status-badge'

const statuses: { value: 'tous' | DeviceStatus; label: string }[] = [
  { value: 'tous', label: 'Tous les états' },
  { value: 'en-ligne', label: 'En ligne' },
  { value: 'degrade', label: 'Dégradé' },
  { value: 'hors-ligne', label: 'Hors ligne' },
  { value: 'maintenance', label: 'Maintenance' },
]
>>>>>>> 1e51af508360d9e283b83ea1cf22957c7779080b

export function InventoryTable() {
  const [token, setToken] = useState('')
  const [machines, setMachines] = useState<Machine[]>([])
  const [query, setQuery] = useState('')
<<<<<<< HEAD
  const [offset, setOffset] = useState(0)
  const [hasMore, setHasMore] = useState(false)
  const [refreshKey, setRefreshKey] = useState(0)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    const savedToken = getStoredAdminToken()
    if (savedToken) setToken(savedToken)
  }, [])

  useEffect(() => {
    if (!token) return

    const controller = new AbortController()
    const timer = window.setTimeout(async () => {
      setLoading(true)
      setError('')
      try {
        const params = new URLSearchParams({
          limit: String(pageSize + 1),
          offset: String(offset),
          search: query.trim(),
        })
        const response = await fetch(`${apiURL}/api/v1/machines?${params}`, {
          headers: { Authorization: `Bearer ${token}` },
          cache: 'no-store',
          signal: controller.signal,
        })
        const result = (await response.json()) as MachinesResponse
        if (response.status === 401) {
          clearStoredAdminToken()
          setToken('')
          throw new Error('Session expirée. Connecte-toi de nouveau.')
        }
        if (!response.ok) {
          throw new Error(result.message ?? 'Impossible de charger l’inventaire.')
        }

        setMachines(result.data.slice(0, pageSize))
        setHasMore(result.data.length > pageSize)
      } catch (requestError) {
        if (controller.signal.aborted) return
        setError(requestError instanceof Error ? requestError.message : 'Erreur de communication avec le serveur.')
      } finally {
        if (!controller.signal.aborted) setLoading(false)
      }
    }, 250)

    return () => {
      window.clearTimeout(timer)
      controller.abort()
    }
  }, [offset, query, refreshKey, token])

  function logout() {
    clearStoredAdminToken()
    setToken('')
    setMachines([])
    setError('')
  }

  if (!token) {
    return (
      <div className="rounded-lg border bg-card">
        <AdminLoginForm onAuthenticated={setToken} />
      </div>
    )
  }
=======
  const [status, setStatus] = useState<'tous' | DeviceStatus>('tous')

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return inventoryDevices.filter(
      (d) =>
        (status === 'tous' || d.status === status) &&
        (!q || [d.hostname, d.ip, d.vendor, d.model, d.site].some((v) => v.toLowerCase().includes(q))),
    )
  }, [query, status])
>>>>>>> 1e51af508360d9e283b83ea1cf22957c7779080b

  return (
    <div className="rounded-lg border bg-card">
      <div className="flex flex-col gap-3 border-b p-3 sm:flex-row sm:items-center">
        <label className="relative flex-1">
<<<<<<< HEAD
          <span className="sr-only">Rechercher une machine</span>
=======
          <span className="sr-only">Filtrer les ordinateurs</span>
>>>>>>> 1e51af508360d9e283b83ea1cf22957c7779080b
          <Search
            className="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
            aria-hidden="true"
          />
          <input
            value={query}
            onChange={(event) => {
              setQuery(event.target.value)
              setOffset(0)
            }}
            placeholder="Nom d’hôte ou adresse MAC…"
            className="h-9 w-full rounded-md border bg-background pl-8 pr-3 text-sm placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          />
        </label>
<<<<<<< HEAD
        <button
          type="button"
          onClick={() => setRefreshKey((value) => value + 1)}
          disabled={loading}
          className="inline-flex h-9 items-center justify-center gap-2 rounded-md border px-3 text-sm text-muted-foreground hover:bg-accent hover:text-foreground disabled:opacity-50"
        >
          <RefreshCw className={`size-3.5 ${loading ? 'animate-spin' : ''}`} aria-hidden="true" />
          Actualiser
        </button>
        <button type="button" onClick={logout} className="h-9 px-2 text-sm text-muted-foreground hover:underline">
          Déconnexion
        </button>
=======
        <div className="flex h-9 items-center rounded-md border bg-background px-3 text-sm text-muted-foreground">
          Type : Ordinateur
        </div>
        <label>
          <span className="sr-only">Filtrer par état</span>
          <select
            value={status}
            onChange={(e) => setStatus(e.target.value as typeof status)}
            className="h-9 rounded-md border bg-background px-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            {statuses.map((s) => (
              <option key={s.value} value={s.value}>
                {s.label}
              </option>
            ))}
          </select>
        </label>
>>>>>>> 1e51af508360d9e283b83ea1cf22957c7779080b
      </div>

      {error && <p role="alert" className="border-b px-4 py-3 text-sm text-destructive">{error}</p>}

      <div className="overflow-x-auto">
        <table className="w-full min-w-[900px] text-sm">
          <thead>
            <tr className="border-b text-left text-xs text-muted-foreground">
              <th className="px-4 py-2.5 font-medium">Nom d’hôte</th>
              <th className="px-4 py-2.5 font-medium">Système</th>
              <th className="px-4 py-2.5 font-medium">Architecture</th>
              <th className="px-4 py-2.5 font-medium">IPv4</th>
              <th className="px-4 py-2.5 font-medium">IPv6</th>
              <th className="px-4 py-2.5 font-medium">Adresse MAC</th>
              <th className="px-4 py-2.5 font-medium">Ajoutée le</th>
            </tr>
          </thead>
          <tbody className="divide-y">
            {machines.map((machine) => (
              <tr key={machine.id} className="transition-colors hover:bg-accent/40">
                <td className="px-4 py-3">
                  <p className="font-mono">{machine.hostname}</p>
                  <p className="font-mono text-[11px] text-muted-foreground">ID {machine.id}</p>
                </td>
                <td className="px-4 py-3 text-muted-foreground">{machine.os || '—'}</td>
                <td className="px-4 py-3 text-muted-foreground">{machine.arch || '—'}</td>
                <td className="px-4 py-3 font-mono">{machine.ipv4 || '—'}</td>
                <td className="px-4 py-3 font-mono">{machine.ipv6 || '—'}</td>
                <td className="px-4 py-3 font-mono">{machine.mac || '—'}</td>
                <td className="px-4 py-3 text-xs text-muted-foreground">{formatCreatedAt(machine.created_at)}</td>
              </tr>
            ))}
            {!loading && machines.length === 0 && (
              <tr>
<<<<<<< HEAD
                <td colSpan={7} className="px-4 py-12 text-center text-sm text-muted-foreground">
                  {query.trim()
                    ? 'Aucune machine ne correspond à cette recherche.'
                    : 'Aucune machine enregistrée. Lance l’agent sur un PC Windows pour l’enrôler automatiquement.'}
                </td>
              </tr>
            )}
            {loading && machines.length === 0 && (
              <tr>
                <td colSpan={7} className="px-4 py-12 text-center text-sm text-muted-foreground">
                  Chargement de l’inventaire…
=======
                <td colSpan={10} className="px-4 py-12 text-center text-sm text-muted-foreground">
                  Aucun ordinateur ne correspond aux filtres.
>>>>>>> 1e51af508360d9e283b83ea1cf22957c7779080b
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>

      <div className="flex items-center justify-between border-t px-4 py-2.5 text-xs text-muted-foreground">
        <span>
<<<<<<< HEAD
          {machines.length > 0
            ? `Machines ${offset + 1}–${offset + machines.length}${hasMore ? ' (suite disponible)' : ''}`
            : 'Aucune machine affichée'}
=======
          {filtered.length} sur {inventoryDevices.length} ordinateurs
>>>>>>> 1e51af508360d9e283b83ea1cf22957c7779080b
        </span>
        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={() => setOffset((value) => Math.max(0, value - pageSize))}
            disabled={offset === 0 || loading}
            className="inline-flex size-7 items-center justify-center rounded border disabled:opacity-40"
            aria-label="Page précédente"
          >
            <ChevronLeft className="size-4" aria-hidden="true" />
          </button>
          <button
            type="button"
            onClick={() => setOffset((value) => value + pageSize)}
            disabled={!hasMore || loading}
            className="inline-flex size-7 items-center justify-center rounded border disabled:opacity-40"
            aria-label="Page suivante"
          >
            <ChevronRight className="size-4" aria-hidden="true" />
          </button>
        </div>
      </div>
    </div>
  )
}
