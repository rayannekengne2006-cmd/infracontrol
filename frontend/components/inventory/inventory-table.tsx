'use client'

import { useCallback, useEffect, useMemo, useState, type FormEvent } from 'react'
import { Plus, RefreshCw, Search } from 'lucide-react'
import type { Device, DeviceStatus } from '@/lib/data'
import { DeviceStatusBadge, UsageBar } from '@/components/status-badge'
import { BackendEmptyState } from '@/components/backend-empty-state'
import { Button } from '@/components/ui/button'
import { clearStoredAdminToken, getApiURL, getStoredAdminToken } from '@/lib/admin-session'

type BackendMachine = {
  id: number
  hostname: string
  os: string
  arch: string
  mac: string
  ipv4: string
  ipv6: string
}

type MachineForm = {
  hostname: string
  os: string
  arch: string
  mac: string
  ipv4: string
  ipv6: string
}

type ApiResponse<T> = {
  data?: T
  message?: string
}

const machineFields: {
  name: keyof MachineForm
  label: string
  required?: boolean
  type?: string
}[] = [
  { name: 'hostname', label: "Nom d'hôte", required: true },
  { name: 'os', label: "Système d'exploitation" },
  { name: 'arch', label: 'Architecture' },
  { name: 'mac', label: 'Adresse MAC' },
  { name: 'ipv4', label: 'Adresse IPv4' },
  { name: 'ipv6', label: 'Adresse IPv6' },
]

const statuses: { value: 'tous' | DeviceStatus; label: string }[] = [
  { value: 'tous', label: 'Tous les états' },
  { value: 'en-ligne', label: 'En ligne' },
  { value: 'degrade', label: 'Dégradé' },
  { value: 'hors-ligne', label: 'Hors ligne' },
  { value: 'maintenance', label: 'Maintenance' },
  { value: 'inconnu', label: 'Inconnu' },
]

function toDevice(machine: BackendMachine): Device {
  return {
    id: String(machine.id),
    hostname: machine.hostname,
    type: 'Ordinateur',
    vendor: '—',
    model: [machine.os, machine.arch].filter(Boolean).join(' · ') || '—',
    ip: machine.ipv4 || machine.ipv6 || '—',
    site: 'Non affecté',
    firmware: '—',
    status: 'inconnu',
    uptime: '—',
  }
}

function emptyMachineForm(): MachineForm {
  return { hostname: '', os: '', arch: '', mac: '', ipv4: '', ipv6: '' }
}

export function InventoryTable() {
  const [devices, setDevices] = useState<Device[]>([])
  const [query, setQuery] = useState('')
  const [status, setStatus] = useState<'tous' | DeviceStatus>('tous')
  const [isLoading, setIsLoading] = useState(true)
  const [loadError, setLoadError] = useState('')
  const [formOpen, setFormOpen] = useState(false)
  const [form, setForm] = useState<MachineForm>(emptyMachineForm)
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [formError, setFormError] = useState('')

  const loadMachines = useCallback(async () => {
    const token = getStoredAdminToken()
    if (!token) {
      clearStoredAdminToken()
      setLoadError('Session administrateur expirée. Reconnectez-vous pour charger les ordinateurs.')
      setIsLoading(false)
      return
    }

    setIsLoading(true)
    setLoadError('')
    try {
      const machines: BackendMachine[] = []
      let offset = 0
      const limit = 100

      while (true) {
        const response = await fetch(`${getApiURL()}/api/v1/machines?limit=${limit}&offset=${offset}`, {
          headers: { Authorization: `Bearer ${token}` },
        })
        const result = (await response.json()) as ApiResponse<BackendMachine[]>

        if (!response.ok) {
          if (response.status === 401) clearStoredAdminToken()
          throw new Error(result.message ?? 'Impossible de charger les ordinateurs.')
        }
        if (!Array.isArray(result.data)) {
          throw new Error('Réponse invalide du serveur lors du chargement des ordinateurs.')
        }

        machines.push(...result.data)
        if (result.data.length < limit) break
        offset += result.data.length
      }

      setDevices(machines.map(toDevice))
    } catch (error) {
      setLoadError(error instanceof Error ? error.message : 'Impossible de charger les ordinateurs.')
    } finally {
      setIsLoading(false)
    }
  }, [])

  useEffect(() => {
    void loadMachines()
  }, [loadMachines])

  async function handleCreateMachine(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setFormError('')

    const token = getStoredAdminToken()
    if (!token) {
      clearStoredAdminToken()
      setFormError('Session administrateur expirée. Reconnectez-vous avant de continuer.')
      return
    }

    setIsSubmitting(true)
    try {
      const payload = Object.fromEntries(
        Object.entries(form).map(([key, value]) => [key, value.trim() || undefined]),
      )
      const response = await fetch(`${getApiURL()}/api/v1/machines`, {
        method: 'POST',
        headers: {
          Authorization: `Bearer ${token}`,
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(payload),
      })
      const result = (await response.json()) as ApiResponse<BackendMachine>

      if (!response.ok) {
        if (response.status === 401) clearStoredAdminToken()
        throw new Error(result.message ?? "Impossible d'ajouter l'ordinateur.")
      }
      if (!result.data || typeof result.data.id !== 'number') {
        throw new Error("Réponse invalide du serveur après l'ajout de l'ordinateur.")
      }

      const createdDevice = toDevice(result.data)
      setDevices((current) =>
        [...current.filter((device) => device.id !== createdDevice.id), createdDevice].sort((a, b) =>
          a.hostname.localeCompare(b.hostname, 'fr'),
        ),
      )
      setForm(emptyMachineForm())
      setFormOpen(false)
    } catch (error) {
      setFormError(error instanceof Error ? error.message : "Impossible d'ajouter l'ordinateur.")
    } finally {
      setIsSubmitting(false)
    }
  }

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return devices.filter(
      (d) =>
        (status === 'tous' || d.status === status) &&
        (!q || [d.hostname, d.ip, d.vendor, d.model, d.site].some((v) => v.toLowerCase().includes(q))),
    )
  }, [devices, query, status])

  return (
    <div className="rounded-lg border bg-card">
      <div className="flex flex-col gap-3 border-b p-3 lg:flex-row lg:items-center">
        <label className="relative flex-1">
          <span className="sr-only">Filtrer les ordinateurs</span>
          <Search
            className="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
            aria-hidden="true"
          />
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Nom d'hôte, IP, constructeur, site…"
            className="h-9 w-full rounded-md border bg-background pl-8 pr-3 text-sm placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          />
        </label>
        <div className="flex flex-wrap items-center gap-2">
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
          <Button variant="outline" onClick={() => void loadMachines()} disabled={isLoading}>
            <RefreshCw aria-hidden="true" className={isLoading ? 'animate-spin' : ''} />
            Actualiser
          </Button>
          <Button onClick={() => setFormOpen((open) => !open)} aria-expanded={formOpen}>
            <Plus aria-hidden="true" />
            Ajouter un ordinateur
          </Button>
        </div>
      </div>

      {loadError && (
        <div role="alert" className="border-b bg-destructive/10 px-4 py-3 text-sm text-destructive">
          {loadError}
        </div>
      )}

      {formOpen && (
        <form id="add-machine-form" onSubmit={handleCreateMachine} className="space-y-4 border-b p-4">
          <h2 className="text-sm font-semibold">Ajouter un ordinateur</h2>
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {machineFields.map(({ name, label, required, type }) => (
              <label key={name} className="space-y-1.5 text-sm">
                <span className="font-medium">
                  {label}
                  {required && <span className="text-destructive"> *</span>}
                </span>
                <input
                  type={type ?? 'text'}
                  required={required}
                  value={form[name]}
                  onChange={(event) =>
                    setForm((current) => ({ ...current, [name]: event.target.value }))
                  }
                  className="h-9 w-full rounded-md border bg-background px-3 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                />
              </label>
            ))}
          </div>
          {formError && <p role="alert" className="text-sm text-destructive">{formError}</p>}
          <div className="flex justify-end gap-2">
            <Button
              type="button"
              variant="outline"
              onClick={() => {
                setFormOpen(false)
                setFormError('')
              }}
              disabled={isSubmitting}
            >
              Annuler
            </Button>
            <Button type="submit" disabled={isSubmitting}>
              {isSubmitting ? 'Ajout en cours…' : "Ajouter l'ordinateur"}
            </Button>
          </div>
        </form>
      )}

      <div className="overflow-x-auto">
        <table className="w-full min-w-[960px] text-sm">
          <thead>
            <tr className="border-b text-left text-xs text-muted-foreground">
              <th className="px-4 py-2.5 font-medium">Nom d&apos;hôte</th>
              <th className="px-4 py-2.5 font-medium">Type</th>
              <th className="px-4 py-2.5 font-medium">Modèle</th>
              <th className="px-4 py-2.5 font-medium">Adresse IP</th>
              <th className="px-4 py-2.5 font-medium">Site</th>
              <th className="px-4 py-2.5 font-medium">Firmware</th>
              <th className="px-4 py-2.5 font-medium">CPU</th>
              <th className="px-4 py-2.5 font-medium">Mém.</th>
              <th className="px-4 py-2.5 font-medium">Uptime</th>
              <th className="px-4 py-2.5 font-medium">État</th>
            </tr>
          </thead>
          <tbody className="divide-y">
            {filtered.map((d) => (
              <tr key={d.id} className="transition-colors hover:bg-accent/40">
                <td className="px-4 py-3">
                  <p className="font-mono text-sm">{d.hostname}</p>
                  <p className="font-mono text-[11px] text-muted-foreground">{d.id}</p>
                </td>
                <td className="px-4 py-3 text-muted-foreground">{d.type}</td>
                <td className="px-4 py-3">
                  <span className="text-muted-foreground">{d.vendor}</span> {d.model}
                </td>
                <td className="px-4 py-3 font-mono">{d.ip}</td>
                <td className="px-4 py-3 text-muted-foreground">{d.site}</td>
                <td className="px-4 py-3 font-mono text-xs text-muted-foreground">{d.firmware}</td>
                <td className="px-4 py-3">
                  <div className="flex w-20 items-center gap-2">
                    {d.cpu === undefined ? (
                      <span className="text-muted-foreground">—</span>
                    ) : (
                      <>
                        <UsageBar value={d.cpu} />
                        <span className="w-8 text-right font-mono text-xs tabular-nums">{d.cpu}%</span>
                      </>
                    )}
                  </div>
                </td>
                <td className="px-4 py-3">
                  <div className="flex w-20 items-center gap-2">
                    {d.memory === undefined ? (
                      <span className="text-muted-foreground">—</span>
                    ) : (
                      <>
                        <UsageBar value={d.memory} />
                        <span className="w-8 text-right font-mono text-xs tabular-nums">{d.memory}%</span>
                      </>
                    )}
                  </div>
                </td>
                <td className="px-4 py-3 font-mono text-xs text-muted-foreground">{d.uptime}</td>
                <td className="px-4 py-3">
                  <DeviceStatusBadge status={d.status} />
                </td>
              </tr>
            ))}
            {filtered.length === 0 && (
              <tr>
                <td colSpan={10}>
                  <BackendEmptyState
                    message={
                      devices.length === 0
                        ? isLoading
                          ? 'Chargement des ordinateurs…'
                          : 'Aucun ordinateur enregistré dans le backend.'
                        : 'Aucun ordinateur ne correspond aux filtres.'
                    }
                  />
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
      <div className="flex items-center justify-between border-t px-4 py-2.5 text-xs text-muted-foreground">
        <span>
          {isLoading
            ? 'Chargement…'
            : `${filtered.length} sur ${devices.length} ordinateurs`}
        </span>
        <span className="font-mono">Historique de collecte indisponible</span>
      </div>
    </div>
  )
}
