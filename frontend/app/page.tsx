import Link from 'next/link'
import { ArrowUpRight, Cpu, Gauge, Server, ShieldAlert } from 'lucide-react'
import { PageHeader, Panel } from '@/components/page-header'
import { StatCard } from '@/components/dashboard/stat-card'
import { TrafficChart } from '@/components/dashboard/traffic-chart'
import { BatteryOverview } from '@/components/dashboard/battery-overview'
import { BackendEmptyState } from '@/components/backend-empty-state'

export default function DashboardPage() {
  return (
    <div className="mx-auto max-w-7xl">
      <PageHeader
        title="Tableau de bord"
        description="Vue d’ensemble de l’infrastructure et de son état."
      />

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard label="Équipements en ligne" value="—" hint="En attente du backend" icon={Server} tone="success" />
        <StatCard label="Alertes ouvertes" value="—" hint="En attente du backend" icon={ShieldAlert} tone="destructive" />
        <StatCard label="CPU moyen" value="—" hint="En attente du backend" icon={Cpu} tone="primary" />
        <StatCard label="Latence réseau" value="—" hint="En attente du backend" icon={Gauge} tone="warning" />
      </div>

      <div className="mt-4 grid grid-cols-1 gap-4 xl:grid-cols-3">
        <Panel
          title="Trafic réseau"
          description="Historique du débit entrant et sortant"
          className="xl:col-span-2"
        >
          <TrafficChart />
        </Panel>

        <Panel
          title="Alertes"
          action={
            <Link href="/alertes" className="inline-flex items-center gap-1 text-xs text-primary hover:underline">
              Tout voir <ArrowUpRight className="size-3" aria-hidden="true" />
            </Link>
          }
        >
          <BackendEmptyState />
        </Panel>
      </div>

      <div className="mt-4">
        <BatteryOverview />
      </div>

      <div className="mt-4 grid grid-cols-1 gap-4 xl:grid-cols-2">
        <Panel title="Sites" description="État des sites supervisés">
          <BackendEmptyState />
        </Panel>

        <Panel title="Charge CPU" description="Équipements les plus sollicités">
          <BackendEmptyState />
        </Panel>
      </div>
    </div>
  )
}
