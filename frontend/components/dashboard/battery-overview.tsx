'use client'

import { useCallback, useEffect, useState } from 'react'
import { Battery, RefreshCw } from 'lucide-react'
import { Panel } from '@/components/page-header'
import { AdminLoginForm } from '@/components/admin-login-form'
import { apiURL, clearStoredAdminToken, getStoredAdminToken } from '@/lib/admin-session'

type BatteryMeasurement = {
  machine_id: number
  hostname: string
  percent: number
  recorded_at: string
}

type MeasurementsResponse = {
  status: string
  data: BatteryMeasurement[]
  message?: string
}

function formatRecordedAt(value: string) {
  return new Intl.DateTimeFormat('fr-FR', {
    dateStyle: 'short',
    timeStyle: 'short',
  }).format(new Date(value))
}

export function BatteryOverview() {
  const [token, setToken] = useState('')
  const [measurements, setMeasurements] = useState<BatteryMeasurement[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const loadMeasurements = useCallback(async (authToken: string) => {
    setLoading(true)
    setError('')
    try {
      const response = await fetch(`${apiURL}/api/v1/metrics/battery`, {
        headers: { Authorization: `Bearer ${authToken}` },
        cache: 'no-store',
      })
      const result = (await response.json()) as MeasurementsResponse
      if (response.status === 401) {
        clearStoredAdminToken()
        setToken('')
        throw new Error('Session expirée. Connecte-toi de nouveau.')
      }
      if (!response.ok) {
        throw new Error(result.message ?? 'Impossible de charger les mesures.')
      }
      setMeasurements(result.data)
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : 'Erreur de communication avec le serveur.')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    const savedToken = getStoredAdminToken()
    if (savedToken) {
      setToken(savedToken)
      void loadMeasurements(savedToken)
    }
  }, [loadMeasurements])

  useEffect(() => {
    if (!token) return
    const timer = window.setInterval(() => {
      void loadMeasurements(token)
    }, 60_000)
    return () => window.clearInterval(timer)
  }, [loadMeasurements, token])

  function logout() {
    clearStoredAdminToken()
    setToken('')
    setMeasurements([])
    setError('')
  }

  return (
    <Panel
      title="Niveau de batterie"
      description="Dernière mesure reçue par machine"
      action={
        token ? (
          <div className="flex items-center gap-3">
            <button
              type="button"
              onClick={() => void loadMeasurements(token)}
              disabled={loading}
              className="inline-flex items-center gap-1 text-xs text-primary hover:underline disabled:opacity-50"
            >
              <RefreshCw className={`size-3 ${loading ? 'animate-spin' : ''}`} aria-hidden="true" />
              Actualiser
            </button>
            <button type="button" onClick={logout} className="text-xs text-muted-foreground hover:underline">
              Déconnexion
            </button>
          </div>
        ) : undefined
      }
    >
      {!token ? (
        <AdminLoginForm
          onAuthenticated={async (authToken) => {
            setToken(authToken)
            await loadMeasurements(authToken)
          }}
        />
      ) : loading && measurements.length === 0 ? (
        <p className="p-4 text-sm text-muted-foreground">Chargement des mesures…</p>
      ) : measurements.length === 0 ? (
        <p className="p-4 text-sm text-muted-foreground">
          Aucune mesure reçue pour le moment. Vérifie que le listener agent est actif et qu’un agent Windows transmet sa batterie.
        </p>
      ) : (
        <ul className="divide-y">
          {measurements.map((measurement) => (
            <li key={measurement.machine_id} className="flex items-center gap-3 px-4 py-3">
              <span className="flex size-9 items-center justify-center rounded-md bg-success/10 text-success">
                <Battery className="size-4" aria-hidden="true" />
              </span>
              <div className="min-w-0 flex-1">
                <p className="truncate font-mono text-sm">{measurement.hostname}</p>
                <p className="text-xs text-muted-foreground">{formatRecordedAt(measurement.recorded_at)}</p>
              </div>
              <div
                className="h-2 w-24 overflow-hidden rounded-full bg-muted"
                role="meter"
                aria-label={`Batterie de ${measurement.hostname}`}
                aria-valuemin={0}
                aria-valuemax={100}
                aria-valuenow={measurement.percent}
              >
                <div
                  className={`h-full rounded-full ${
                    measurement.percent <= 20 ? 'bg-destructive' : measurement.percent <= 50 ? 'bg-warning' : 'bg-success'
                  }`}
                  style={{ width: `${measurement.percent}%` }}
                />
              </div>
              <span className="w-12 text-right font-mono text-sm tabular-nums">{measurement.percent}%</span>
            </li>
          ))}
        </ul>
      )}
      {error && <p role="alert" className="border-t px-4 py-3 text-sm text-destructive">{error}</p>}
    </Panel>
  )
}
