'use client'

import { useState } from 'react'
import type { FormEvent } from 'react'
import { loginAdmin } from '@/lib/admin-session'

export function AdminLoginForm({
  onAuthenticated,
}: {
  onAuthenticated: (token: string) => void | Promise<void>
}) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setLoading(true)
    setError('')
    try {
      const token = await loginAdmin(username, password)
      setPassword('')
      await onAuthenticated(token)
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : 'Erreur de communication avec le serveur.')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="p-4">
      <p className="mb-3 text-sm text-muted-foreground">Connecte-toi avec ton compte administrateur pour consulter les données.</p>
      <form onSubmit={submit} className="grid gap-3 sm:grid-cols-[1fr_1fr_auto] sm:items-end">
        <label className="grid gap-1 text-xs text-muted-foreground">
          Nom d’utilisateur
          <input
            required
            autoComplete="username"
            value={username}
            onChange={(event) => setUsername(event.target.value)}
            className="h-9 rounded-md border bg-background px-3 text-sm text-foreground"
          />
        </label>
        <label className="grid gap-1 text-xs text-muted-foreground">
          Mot de passe
          <input
            required
            type="password"
            autoComplete="current-password"
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            className="h-9 rounded-md border bg-background px-3 text-sm text-foreground"
          />
        </label>
        <button
          type="submit"
          disabled={loading}
          className="h-9 rounded-md bg-primary px-4 text-sm font-medium text-primary-foreground disabled:opacity-50"
        >
          {loading ? 'Connexion…' : 'Connexion'}
        </button>
      </form>
      {error && <p role="alert" className="mt-3 text-sm text-destructive">{error}</p>}
    </div>
  )
}
