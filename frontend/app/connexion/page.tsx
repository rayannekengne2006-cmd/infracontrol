import type { Metadata } from 'next'
import { LoginForm } from '@/components/login-form'

export const metadata: Metadata = { title: 'Connexion — Infracontrol' }

export default function LoginPage() {
  return (
    <main className="grid min-h-dvh bg-background md:grid-cols-2">
      <section className="relative hidden overflow-hidden border-r bg-sidebar p-12 md:flex md:flex-col md:justify-between lg:p-16">
        <div className="absolute -left-24 -top-24 size-80 rounded-full bg-primary/10 blur-3xl" aria-hidden="true" />
        <div className="relative flex items-center gap-3">
          <span className="flex size-10 items-center justify-center rounded-lg bg-sidebar-primary text-sidebar-primary-foreground">
            <span className="text-lg font-semibold">I</span>
          </span>
          <span className="text-lg font-semibold tracking-tight">Infracontrol</span>
        </div>
        <div className="relative max-w-lg">
          <p className="font-mono text-xs uppercase tracking-[0.2em] text-primary">Gestion de l’infrastructure</p>
          <h1 className="mt-5 text-4xl font-semibold tracking-tight lg:text-5xl">
            Gardez le contrôle de votre parc informatique.
          </h1>
          <p className="mt-5 max-w-md text-base leading-7 text-muted-foreground">
            Supervision, inventaire et outils réseau réunis dans un espace conçu pour votre équipe.
          </p>
        </div>
        <p className="relative text-xs text-muted-foreground">Infracontrol · Administration réseau</p>
      </section>

      <section className="flex min-h-dvh items-center justify-center px-5 py-12 sm:px-8">
        <div className="w-full max-w-md">
          <div className="mb-10 flex items-center gap-3 md:hidden">
            <span className="flex size-9 items-center justify-center rounded-lg bg-primary text-primary-foreground">
              <span className="font-semibold">I</span>
            </span>
            <span className="font-semibold tracking-tight">Infracontrol</span>
          </div>
          <p className="font-mono text-xs uppercase tracking-[0.18em] text-primary">Espace sécurisé</p>
          <h2 className="mt-3 text-3xl font-semibold tracking-tight">Connexion</h2>
          <p className="mt-2 text-sm text-muted-foreground">
            Saisis les identifiants du compte administrateur pour accéder à Infracontrol.
          </p>
          <LoginForm />
          <p className="mt-8 text-center text-xs leading-5 text-muted-foreground">
            La session reste active jusqu’à la fermeture de cet onglet ou l’expiration du token.
          </p>
        </div>
      </section>
    </main>
  )
}
