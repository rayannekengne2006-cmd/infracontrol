import type { Metadata } from 'next'
import { PageHeader, Panel } from '@/components/page-header'
import { BackendEmptyState } from '@/components/backend-empty-state'

export const metadata: Metadata = { title: 'Gestion des réseaux — Infracontrol' }

export default function NetworksPage() {
  return (
    <div className="mx-auto max-w-7xl">
      <PageHeader
        title="Gestion des réseaux"
        description="VLAN, sous-réseaux et utilisation du plan d'adressage IP (IPAM)."
      />

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <div className="rounded-lg border bg-card p-4">
          <p className="text-sm text-muted-foreground">VLAN configurés</p>
          <p className="mt-2 font-mono text-3xl font-semibold tabular-nums">—</p>
        </div>
        <div className="rounded-lg border bg-card p-4">
          <p className="text-sm text-muted-foreground">Adresses IP attribuées</p>
          <p className="mt-2 font-mono text-3xl font-semibold tabular-nums">—</p>
        </div>
        <div className="rounded-lg border bg-card p-4">
          <p className="text-sm text-muted-foreground">Sous-réseaux saturés (≥ 85%)</p>
          <p className="mt-2 font-mono text-3xl font-semibold tabular-nums text-warning">—</p>
        </div>
      </div>

      <Panel title="Plan d'adressage" description="Segments de couche 2 et passerelles associées" className="mt-4">
        <div className="overflow-x-auto">
          <table className="w-full min-w-[820px] text-sm">
            <thead>
              <tr className="border-b text-left text-xs text-muted-foreground">
                <th className="px-4 py-2.5 font-medium">VLAN</th>
                <th className="px-4 py-2.5 font-medium">Nom</th>
                <th className="px-4 py-2.5 font-medium">Sous-réseau</th>
                <th className="px-4 py-2.5 font-medium">Passerelle</th>
                <th className="px-4 py-2.5 font-medium">Site</th>
                <th className="px-4 py-2.5 font-medium">DHCP</th>
                <th className="px-4 py-2.5 font-medium">Utilisation</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              <tr>
                <td colSpan={7}>
                  <BackendEmptyState />
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </Panel>
    </div>
  )
}
