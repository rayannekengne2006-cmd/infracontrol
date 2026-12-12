'use client'

import { useState, type FormEvent } from 'react'
import { Activity, BellRing, Building2, CircleHelp, Info, Save, ShieldCheck } from 'lucide-react'
import { Panel } from '@/components/page-header'
import { sites } from '@/lib/data'

type SettingsDraft = {
  pollingInterval: string
  cpuThreshold: string
  memoryThreshold: string
  notifyCritical: boolean
  notifyMajor: boolean
  enabledSites: string[]
}

const initialSettings: SettingsDraft = {
  pollingInterval: '60',
  cpuThreshold: '85',
  memoryThreshold: '85',
  notifyCritical: true,
  notifyMajor: true,
  enabledSites: sites.map((site) => site.name),
}

export function SettingsForm() {
  const [settings, setSettings] = useState<SettingsDraft>(initialSettings)
  const [notice, setNotice] = useState('')

  function updateSettings(update: Partial<SettingsDraft>) {
    setSettings((current) => ({ ...current, ...update }))
    setNotice('')
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setNotice(
      'Modifications conservées temporairement dans cette page. Elles ne sont pas transmises au service de supervision.',
    )
  }

  function toggleSite(siteName: string) {
    const enabled = settings.enabledSites.includes(siteName)
    updateSettings({
      enabledSites: enabled
        ? settings.enabledSites.filter((name) => name !== siteName)
        : [...settings.enabledSites, siteName],
    })
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      <div className="flex items-start gap-3 rounded-lg border border-primary/20 bg-primary/5 p-4 text-sm">
        <Info className="mt-0.5 size-4 shrink-0 text-primary" aria-hidden="true" />
        <p className="text-muted-foreground">
          Mode démonstration : vous pouvez modifier ces préférences, mais elles ne sont pas persistées et n’affectent
          pas la supervision réelle.
        </p>
      </div>

      <div className="grid gap-4 xl:grid-cols-2">
        <Panel title="Collecte et supervision" description="Fréquence de contrôle et seuils de ressources">
          <div className="space-y-5 p-4">
            <label className="block space-y-2">
              <span className="text-sm font-medium">Intervalle de collecte</span>
              <span className="block text-xs text-muted-foreground">
                Fréquence théorique de vérification des équipements supervisés.
              </span>
              <select
                value={settings.pollingInterval}
                onChange={(event) => updateSettings({ pollingInterval: event.target.value })}
                className="h-10 w-full rounded-md border bg-background px-3 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              >
                <option value="30">Toutes les 30 secondes</option>
                <option value="60">Toutes les minutes</option>
                <option value="300">Toutes les 5 minutes</option>
              </select>
            </label>

            <div className="grid gap-4 sm:grid-cols-2">
              <label className="space-y-2">
                <span className="text-sm font-medium">Seuil CPU (%)</span>
                <input
                  type="number"
                  min="1"
                  max="100"
                  required
                  value={settings.cpuThreshold}
                  onChange={(event) => updateSettings({ cpuThreshold: event.target.value })}
                  className="h-10 w-full rounded-md border bg-background px-3 font-mono text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                />
              </label>
              <label className="space-y-2">
                <span className="text-sm font-medium">Seuil mémoire (%)</span>
                <input
                  type="number"
                  min="1"
                  max="100"
                  required
                  value={settings.memoryThreshold}
                  onChange={(event) => updateSettings({ memoryThreshold: event.target.value })}
                  className="h-10 w-full rounded-md border bg-background px-3 font-mono text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                />
              </label>
            </div>
          </div>
        </Panel>

        <Panel title="Notifications" description="Choisissez les alertes à signaler">
          <div className="divide-y">
            <label className="flex cursor-pointer items-start gap-3 p-4">
              <input
                type="checkbox"
                checked={settings.notifyCritical}
                onChange={(event) => updateSettings({ notifyCritical: event.target.checked })}
                className="mt-0.5 size-4 accent-primary"
              />
              <span className="min-w-0 flex-1">
                <span className="block text-sm font-medium">Alertes critiques</span>
                <span className="mt-1 block text-xs text-muted-foreground">
                  Équipement hors ligne ou service indisponible.
                </span>
              </span>
              <span className="rounded-full bg-destructive/10 px-2 py-0.5 text-xs font-medium text-destructive">
                Critique
              </span>
            </label>
            <label className="flex cursor-pointer items-start gap-3 p-4">
              <input
                type="checkbox"
                checked={settings.notifyMajor}
                onChange={(event) => updateSettings({ notifyMajor: event.target.checked })}
                className="mt-0.5 size-4 accent-primary"
              />
              <span className="min-w-0 flex-1">
                <span className="block text-sm font-medium">Alertes majeures</span>
                <span className="mt-1 block text-xs text-muted-foreground">
                  Seuils de ressources dépassés ou incidents réseau importants.
                </span>
              </span>
              <span className="rounded-full bg-warning/15 px-2 py-0.5 text-xs font-medium text-warning">
                Majeure
              </span>
            </label>
            <div className="flex items-start gap-3 p-4">
              <BellRing className="mt-0.5 size-4 text-muted-foreground" aria-hidden="true" />
              <p className="text-xs leading-5 text-muted-foreground">
                Les canaux e-mail et SMS seront configurables après connexion à un service de notification.
              </p>
            </div>
          </div>
        </Panel>

        <Panel title="Sites supervisés" description="Incluez ou excluez des sites de cette configuration">
          <ul className="divide-y">
            {sites.map((site) => {
              const enabled = settings.enabledSites.includes(site.name)
              return (
                <li key={site.name}>
                  <label className="flex cursor-pointer items-center gap-3 px-4 py-3">
                    <input
                      type="checkbox"
                      checked={enabled}
                      onChange={() => toggleSite(site.name)}
                      className="size-4 accent-primary"
                    />
                    <Building2 className="size-4 text-muted-foreground" aria-hidden="true" />
                    <span className="min-w-0 flex-1">
                      <span className="block truncate text-sm font-medium">{site.name}</span>
                      <span className="block text-xs text-muted-foreground">
                        {site.devices} {site.devices === 1 ? 'équipement' : 'équipements'} · {site.latency} ms
                      </span>
                    </span>
                    <span
                      className={enabled ? 'text-xs text-success' : 'text-xs text-muted-foreground'}
                    >
                      {enabled ? 'Inclus' : 'Exclu'}
                    </span>
                  </label>
                </li>
              )
            })}
          </ul>
        </Panel>

        <div className="grid gap-4">
          <Panel title="Intégrations" description="État des services externes">
            <div className="space-y-3 p-4">
              <div className="flex items-center justify-between gap-3">
                <div className="flex items-center gap-3">
                  <Activity className="size-4 text-muted-foreground" aria-hidden="true" />
                  <span className="text-sm">Collecte SNMP</span>
                </div>
                <span className="rounded-full bg-muted px-2 py-1 text-xs text-muted-foreground">
                  Démonstration
                </span>
              </div>
              <div className="flex items-center justify-between gap-3">
                <div className="flex items-center gap-3">
                  <BellRing className="size-4 text-muted-foreground" aria-hidden="true" />
                  <span className="text-sm">Notifications e-mail</span>
                </div>
                <span className="rounded-full bg-muted px-2 py-1 text-xs text-muted-foreground">
                  Non configurées
                </span>
              </div>
            </div>
          </Panel>

          <Panel title="Accès et sécurité" description="Gestion des comptes et des rôles">
            <div className="flex items-start gap-3 p-4">
              <ShieldCheck className="mt-0.5 size-4 text-muted-foreground" aria-hidden="true" />
              <p className="text-xs leading-5 text-muted-foreground">
                La connexion et les rôles affichés sont des éléments de démonstration. La gestion des utilisateurs
                nécessite un service d’authentification.
              </p>
            </div>
          </Panel>
        </div>
      </div>

      <div className="flex flex-col gap-3 border-t pt-4 sm:flex-row sm:items-center sm:justify-between">
        <p className="flex items-center gap-2 text-xs text-muted-foreground">
          <CircleHelp className="size-4" aria-hidden="true" />
          Ces paramètres sont temporaires et seront réinitialisés au rechargement.
        </p>
        <div className="flex items-center gap-3">
          {notice && (
            <p role="status" className="text-xs text-muted-foreground">
              {notice}
            </p>
          )}
          <button
            type="submit"
            className="inline-flex h-9 items-center justify-center gap-2 rounded-md bg-primary px-3 text-sm font-medium text-primary-foreground transition hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
          >
            <Save className="size-4" aria-hidden="true" />
            Enregistrer les modifications
          </button>
        </div>
      </div>
    </form>
  )
}
