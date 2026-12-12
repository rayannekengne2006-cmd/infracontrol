# Guide de maîtrise du frontend — Infracontrol

Ce document décrit **l'intégralité du frontend tel qu'il existe aujourd'hui**, fichier par fichier, ligne par ligne là où ça compte. Il ne parle pas d'une app générique : chaque classe CSS, chaque variable et chaque comportement cité ici est réellement présent dans le code.

Objectif : après lecture, tu dois pouvoir **ajouter/retirer/réordonner un onglet, changer une colonne, changer un filtre, changer les couleurs, changer les polices, changer le thème entier**, sans chercher au hasard.

---

## Sommaire

1. [La stack réelle (et pourquoi il n'y a pas de `tailwind.config.js`)](#1-la-stack-réelle-et-pourquoi-il-ny-a-pas-de-tailwindconfigjs)
2. [Carte du code : qui affiche quoi](#2-carte-du-code--qui-affiche-quoi)
3. [Le flux de rendu, étape par étape](#3-le-flux-de-rendu-étape-par-étape)
4. [Server Components vs Client Components (`'use client'`)](#4-server-components-vs-client-components-use-client)
5. [Les données : `lib/data.ts`](#5-les-données--libdatats)
6. [Les onglets / la navigation (le point n°1 à maîtriser)](#6-les-onglets--la-navigation)
7. [Recette : ajouter, retirer, renommer, réordonner un onglet](#7-recette--ajouter-retirer-renommer-réordonner-un-onglet)
8. [Les couleurs et le thème (le point n°2 à maîtriser)](#8-les-couleurs-et-le-thème)
9. [Recettes de thème concrètes](#9-recettes-de-thème-concrètes)
10. [Les composants partagés et leurs variantes](#10-les-composants-partagés-et-leurs-variantes)
11. [Recettes pour modifier les pages et les tableaux](#11-recettes-pour-modifier-les-pages-et-les-tableaux)
12. [Responsive : les breakpoints utilisés](#12-responsive--les-breakpoints-utilisés)
13. [`cn()` : comment surcharger un style proprement](#13-cn--comment-surcharger-un-style-proprement)
14. [Accessibilité : les conventions déjà en place](#14-accessibilité--les-conventions-déjà-en-place)
15. [Pièges et bugs connus à corriger en priorité](#15-pièges-et-bugs-connus-à-corriger-en-priorité)
16. [Brancher de vraies données (API) plus tard](#16-brancher-de-vraies-données-api-plus-tard)
17. [Workflow de travail et vérifications](#17-workflow-de-travail-et-vérifications)
18. [Checklist avant chaque modification](#18-checklist-avant-chaque-modification)

---

## 1. La stack réelle (et pourquoi il n'y a pas de `tailwind.config.js`)

D'après `package.json` :

| Rôle | Paquet | Version | Où ça se voit |
| --- | --- | --- | --- |
| Framework | `next` | 16.4.3 | `app/` (App Router) |
| UI | `react` / `react-dom` | 19 | partout |
| Langage | `typescript` | 5.7.3 | `strict: true` |
| Styles | `tailwindcss` + `@tailwindcss/postcss` | 4.3.x | `app/globals.css` |
| Variantes de classes | `class-variance-authority` | 0.7.1 | `components/ui/button.tsx` |
| Fusion de classes | `clsx` + `tailwind-merge` | — | `lib/utils.ts` |
| Icônes | `lucide-react` | 1.16 | tous les composants |
| Graphiques | `recharts` | 3.10 | `components/dashboard/traffic-chart.tsx` |
| Primitives UI | `@base-ui/react` | 1.5 | `components/ui/button.tsx` |
| Animations CSS | `tw-animate-css` | 1.4 | `globals.css` |
| Polices | `next/font/google` (Geist, Geist Mono) | — | `app/layout.tsx` |

**Points structurants à retenir :**

- **Tailwind v4** : il n'y a **aucun** `tailwind.config.js`. La config (couleurs, rayons, polices) est entièrement dans `app/globals.css` via les directives `@theme inline`, `@custom-variant` et `@layer base`. Si tu cherches un réglage Tailwind et qu'il n'est pas dans le JSX, il est dans ce fichier.
- **`components.json`** est le manifeste shadcn (`style: "base-nova"`, `iconLibrary: "lucide"`, alias `@/components`, `@/lib`). C'est lui qui détermine où `npx shadcn add ...` écrirait les nouveaux composants.
- **Alias `@/`** = la racine de `frontend/` (défini dans `tsconfig.json` → `paths: { "@/*": ["./*"] }`). Donc `@/lib/data` = `frontend/lib/data.ts`.
- Il n'y a **ni ESLint ni test runner** installé. La vérification de référence est `npm run build` (typecheck + build Next).

---

## 2. Carte du code : qui affiche quoi

```
app/
├── layout.tsx                 ← squelette GLOBAL : <html> et AppShell
├── globals.css                ← TOUS les tokens de couleur/rayon + base Tailwind
├── page.tsx                   ← / Tableau de bord
├── connexion/page.tsx         ← /connexion (formulaire de connexion)
├── parametres/page.tsx        ← /parametres (réglages de démonstration)
├── inventaire/page.tsx        ← /inventaire (ordinateurs filtrables, client)
├── diagnostic/page.tsx        ← /diagnostic (console simulée, client)
├── reseaux/page.tsx           ← /reseaux (tableau VLAN statique, server)
├── alertes/page.tsx           ← /alertes (liste + acquittement, client)
└── audit/page.tsx             ← /audit (journal filtrable, client)

components/
├── app-shell.tsx              ← affiche la navigation sauf sur /connexion
├── app-sidebar.tsx            ← navigation latérale + drawer mobile + carte utilisateur
├── app-header.tsx             ← fil d'Ariane + recherche + indicateur + toggle thème + cloche
├── login-form.tsx             ← formulaire de connexion de démonstration
├── theme-script.tsx           ← anti-flash : applique .dark avant le 1er paint
├── theme-toggle.tsx           ← bouton clair/sombre
├── page-header.tsx            ← <PageHeader> (titre + description + actions) et <Panel>
├── status-badge.tsx           ← <DeviceStatusBadge>, <SeverityBadge>, <UsageBar>
├── ui/button.tsx              ← <Button> (variantes + tailles, base-ui)
├── dashboard/stat-card.tsx    ← <StatCard> (les 4 cartes KPI)
├── dashboard/traffic-chart.tsx← <TrafficChart> (Recharts, aire)
├── inventory/inventory-table.tsx ← tableau + filtres inventaire
├── settings/settings-form.tsx ← réglages modifiables non persistés
├── diagnostic/diagnostic-console.tsx ← console interactive simulée
├── alerts/alerts-list.tsx     ← compteurs + filtres + acquittement
└── audit/audit-log.tsx        ← tableau journal + recherche/filtres

lib/
├── navigation.ts              ← SOURCE DE VÉRITÉ des onglets (navItems)
├── data.ts                    ← toutes les données de démo + leurs types
└── utils.ts                   ← cn()
```

Règle mentale simple : **`lib/navigation.ts` = les onglets**, **`app/globals.css` = le thème**, **`lib/data.ts` = le contenu**, **`app/*/page.tsx` = la composition d'une page**, **`components/*` = les blocs réutilisables**.

---

## 3. Le flux de rendu, étape par étape

`app/layout.tsx` est le seul layout. Il fait, dans l'ordre :

1. Charge deux polices Google via `next/font/google` en variables CSS :
   ```ts
   const geistSans = Geist({ subsets: ['latin'], variable: '--font-geist-sans' })
   const geistMono = Geist_Mono({ subsets: ['latin'], variable: '--font-geist-mono' })
   ```
2. Exporte `metadata` (titre/description/icônes de l'onglet navigateur) et `viewport` (`colorScheme: 'light dark'` + `themeColor` clair `#f9fafb` / sombre `#14161b` — la barre du navigateur mobile).
3. Rend :
   ```tsx
   <html lang="fr" suppressHydrationWarning className={`${geistSans.variable} ${geistMono.variable} bg-background`}>
     <head><ThemeScript /></head>
     <body className="antialiased">
       <div className="flex min-h-dvh">
         <AppSidebar />
         <div className="flex min-w-0 flex-1 flex-col">
           <AppHeader />
           <main className="flex-1 px-4 py-6 md:px-8">{children}</main>
         </div>
       </div>
     </body>
   </html>
   ```

Conséquences directes que tu dois connaître :

- **`min-w-0`** sur la colonne de droite est indispensable : sans lui, les tableaux larges (`min-w-[960px]`) forcent la page entière à déborder horizontalement au lieu de scroller dans leur conteneur `overflow-x-auto`.
- **`bg-background` sur `<html>`** évite un fond blanc pendant l'hydratation.
- **`suppressHydrationWarning`** est là parce que `ThemeScript` modifie `class` et `style` de `<html>` avant React. Ne le retire pas.
- **`{children}`** reçoit la page courante (`app/page.tsx`, `app/audit/page.tsx`…).
- **`Analytics`** n'est monté qu'en production (`process.env.NODE_ENV === 'production'`).
- Les pages n'ont pas de layout propre : elles sont toutes rendues dans le même `<main>`, avec leur propre `<div className="mx-auto max-w-7xl">` pour la largeur.

---

## 4. Server Components vs Client Components (`'use client'`)

Par défaut, tout fichier de l'App Router est un **Server Component** : il ne peut pas utiliser `useState`, `useEffect`, `onClick`, `usePathname`, etc. Pour l'activer, il faut `'use client'` en **toute première ligne**.

État actuel :

| Fichier | Type | Pourquoi |
| --- | --- | --- |
| `app/layout.tsx` | Server | structure, metadata |
| `app/page.tsx` | Server | calcule les KPI côté serveur, pas d'interaction |
| `app/reseaux/page.tsx` | Server | tableau statique |
| `app/alertes/page.tsx` | Server | délègue à `AlertsList` (client) |
| `app/*/page.tsx` (autres) | Server | idem |
| `components/app-sidebar.tsx` | Client | `usePathname`, drawer mobile |
| `components/app-header.tsx` | Client | `usePathname`, `ThemeToggle` |
| `components/theme-toggle.tsx` | Client | state + DOM |
| `components/dashboard/traffic-chart.tsx` | Client | Recharts est client-only |
| `components/inventory/inventory-table.tsx` | Client | filtres |
| `components/diagnostic/diagnostic-console.tsx` | Client | timers + state |
| `components/alerts/alerts-list.tsx` | Client | acquittement |
| `components/audit/audit-log.tsx` | Client | filtres |
| `components/page-header.tsx`, `status-badge.tsx`, `dashboard/stat-card.tsx`, `ui/button.tsx` | Server-compatibles | purs rendus, pas de hook |

**La règle d'or** : garde les pages en Server Component et isole l'interactivité dans un composant enfant `'use client'`. C'est exactement le schéma déjà utilisé pour `/alertes`, `/inventaire`, `/diagnostic`, `/audit`. Si tu ajoutes un `onChange` dans une page serveur, le build échoue — crée plutôt un composant client.

---

## 5. Les données : `lib/data.ts`

Tout est typé et exporté depuis un seul module. **Modifier l'affichage commence souvent ici.**

Types exportés :

```ts
DeviceStatus = 'en-ligne' | 'degrade' | 'hors-ligne' | 'maintenance'
DeviceType   = 'Routeur' | 'Commutateur' | 'Pare-feu' | "Point d'accès" | 'Serveur' | 'Ordinateur'
Severity     = 'critique' | 'majeure' | 'mineure' | 'info'
AuditAction  = 'config' | 'connexion' | 'creation' | 'suppression' | 'systeme'
Device, Alert, Vlan, AuditEntry
```

Exports de données :

| Export | Contenu | Consommé par |
| --- | --- | --- |
| `devices` (12) | équipements réseau : `id, hostname, type, vendor, model, ip, site, firmware, status, cpu, memory, uptime` | `app/page.tsx` |
| `inventoryDevices` (5) | ordinateurs avec les mêmes champs que `Device` | `inventory-table.tsx` |
| `alerts` (8) | alertes : `id, title, source, severity, time, description, acknowledged` | `app/page.tsx`, `app-sidebar.tsx`, `alerts-list.tsx` |
| `vlans` (8) | `id, name, subnet, gateway, site, used, total, dhcp` | `app/reseaux/page.tsx` |
| `auditEntries` (10) | `id, timestamp, user, action, target, detail, ip, result` | `audit-log.tsx` |
| `trafficData` (24 pts) | généré : `{ hour, inbound, outbound }` | `traffic-chart.tsx` |
| `sites` (4) | `name, devices, latency, availability, status` | `app/page.tsx` |

Deux choses à comprendre :

1. **Les libellés d'état ne vivent pas dans `data.ts`.** `'en-ligne'` est une clé technique ; « En ligne » + la couleur sont dans `components/status-badge.tsx`. Si tu renommes un état dans les données, tu dois mettre à jour les `Record<...>` de `status-badge.tsx` **et** les `<option>` de `inventory-table.tsx` (TypeScript t'alertera sur les `Record`, pas sur les `<option>`).
2. **`trafficData` est calculé** avec `Math.sin` + modulo : le graphique a une forme stable et réaliste mais aucune dépendance à une API.

---

## 6. Les onglets / la navigation

### 6.1 Source de vérité : `lib/navigation.ts`

```ts
export type NavItem = {
  href: string      // route Next (dossier dans app/)
  label: string     // texte affiché dans la sidebar ET le fil d'Ariane
  icon: LucideIcon  // composant lucide, pas une string
  description: string // disponible, non affichée dans la sidebar aujourd'hui
}

export const navItems: NavItem[] = [ /* 6 modules */ ]
export const systemNavItems: NavItem[] = [ /* Paramètres */ ]
```

Modules : `/` Tableau de bord · `/inventaire` · `/diagnostic` · `/reseaux` · `/alertes` · `/audit`. Dans la section « Système » : `/parametres`.

`findNavItem(pathname)` cherche dans les deux listes et renvoie l'item courant, avec la règle : `'/'` ne matche que `'/'` exactement, les autres matchent par préfixe (`pathname.startsWith(item.href)`). C'est ce qui alimente le fil d'Ariane du header.

### 6.2 Rendu : `components/app-sidebar.tsx`

Le composant fait quatre choses :

1. **Drawer mobile** : bouton hamburger `fixed left-3 top-3 … md:hidden`, overlay `fixed inset-0 bg-black/60 backdrop-blur-sm`, fermeture auto quand `pathname` change (`useEffect(() => setOpen(false), [pathname])`).
2. **`<aside>`** : `fixed … w-64 … md:sticky md:top-0 md:h-dvh` + `translate-x-0` / `-translate-x-full` selon `open`. La largeur du menu est **`w-64` (16rem = 256px)**.
3. **En-tête de marque** : logo `Activity` dans un carré `bg-sidebar-primary`, nom « Infracontrol », sous-titre `v4.2.1 · prod` (texte en dur). `AppShell` masque la navigation sur `/connexion`.
4. **Deux listes** : « Modules » (`navItems` mappés) et « Système » (`systemNavItems`, dont Paramètres, puis Support qui reste un simple `<span>` inactif).

Le rendu de chaque item, tel quel :

```tsx
{navItems.map((item) => {
  const active = item.href === '/' ? pathname === '/' : pathname.startsWith(item.href)
  const Icon = item.icon
  return (
    <li key={item.href}>
      <Link href={item.href} aria-current={active ? 'page' : undefined}
        className={cn('group relative flex items-center gap-3 rounded-md px-2.5 py-2 text-sm transition-colors',
          active ? 'bg-sidebar-accent text-sidebar-accent-foreground'
                 : 'text-sidebar-foreground/75 hover:bg-sidebar-accent/60 hover:text-sidebar-accent-foreground')}>
        {active && <span className="absolute inset-y-1.5 left-0 w-0.5 rounded-full bg-sidebar-primary" />}
        <Icon className={cn('size-4 shrink-0', active ? 'text-sidebar-primary' : 'text-muted-foreground')} />
        <span className="truncate">{item.label}</span>
        {item.href === '/alertes' && openAlertCount > 0 && (
          <span className="ml-auto rounded bg-destructive/15 px-1.5 py-0.5 font-mono text-[10px] font-medium text-destructive">
            {openAlertCount}
          </span>
        )}
      </Link>
    </li>
  )
})}
```

Points à retenir pour la personnalisation :

- **L'indicateur d'onglet actif** est la petite barre verticale `absolute inset-y-1.5 left-0 w-0.5 bg-sidebar-primary` : change sa largeur (`w-0.5` → `w-1`), sa couleur (`bg-sidebar-primary` → `bg-primary`), ou remplace-la par un fond.
- **Le badge d'alertes** est conditionné par `item.href === '/alertes'` **et** une variable calculée **une seule fois, au chargement du module** :
  ```ts
  const openAlertCount = alerts.filter((a) => !a.acknowledged).length
  ```
  C'est une constante statique issue de `lib/data.ts` : acquitter une alerte dans `/alertes` **ne décrémente pas** ce badge tant que la page n'est pas rechargée. Pour un vrai compteur vivant, il faut un contexte React ou un store partagé (voir §15).
- Le libellé est `truncate` : un nom très long sera tronqué avec « … » plutôt que casser la sidebar.
- Le pied de sidebar (avatar « AM », « Alexandre Martin », « Ingénieur réseau · Admin », point vert `bg-success`) est **entièrement statique**, en dur dans ce fichier.

### 6.3 Le fil d'Ariane : `components/app-header.tsx`

```tsx
const current = findNavItem(pathname)
...
<span className="hidden text-muted-foreground sm:inline">Organisation</span>
<ChevronRight className="hidden size-3.5 text-muted-foreground sm:inline" />
<span className="truncate font-medium">{current?.label ?? 'Console'}</span>
```

Donc : **le fil d'Ariane est dérivé de `label` dans `navItems`**. Renommer l'onglet renomme le header automatiquement. Le premier segment « Organisation » est en dur.

Le reste du header :
- champ de **recherche décoratif** (input non contrôlé, aucun handler, rien ne filtre) ;
- badge clavier `Ctrl K` **décoratif** ;
- pastille « Collecte active » avec `animate-ping` ;
- `<ThemeToggle />` ;
- cloche cliquable vers `/alertes` avec un point `bg-destructive` **toujours affiché** (pas de vraie logique de compteur).

`h-14 … pl-14 pr-4 md:px-8` : le `pl-14` réserve la place du hamburger mobile à gauche. `sticky top-0 z-30`.

---

## 7. Recette : ajouter, retirer, renommer, réordonner un onglet

### Ajouter un onglet « Sauvegardes »

1. Crée `app/sauvegardes/page.tsx` :

```tsx
import type { Metadata } from 'next'
import { PageHeader } from '@/components/page-header'

export const metadata: Metadata = { title: 'Sauvegardes — Infracontrol' }

export default function BackupsPage() {
  return (
    <div className="mx-auto max-w-7xl">
      <PageHeader title="Sauvegardes" description="Derniers exports de configuration." />
      {/* contenu */}
    </div>
  )
}
```

2. Ajoute l'entrée dans `lib/navigation.ts` (import de l'icône lucide en haut du fichier) :

```ts
import { DatabaseBackup } from 'lucide-react'   // + l'export dans l'import existant

{
  href: '/sauvegardes',
  label: 'Sauvegardes',
  icon: DatabaseBackup,
  description: 'Exports de configuration et historique de restauration',
}
```

L'onglet apparaît immédiatement dans la sidebar **et** le fil d'Ariane fonctionne. **Aucun autre fichier à toucher.**

### Retirer un onglet

- Pour **masquer** l'onglet mais garder la page accessible par URL : supprime simplement l'entrée de `navItems`. Le fil d'Ariane affichera alors `Console` (fallback `current?.label ?? 'Console'`).
- Pour **supprimer** la fonctionnalité : supprime l'entrée **et** le dossier `app/<module>/`.
- Vérifie les liens croisés : `/alertes` est référencé en dur dans `app/page.tsx` (« Tout voir ») et dans `app-header.tsx` (cloche).

### Renommer un onglet

Change `label`. Fais attention : `app-sidebar.tsx` et `app-header.tsx` lisent tous les deux `navItems`, donc c'est synchronisé. Les `<h1>` des pages (`<PageHeader title=…>`) sont **indépendants** : renomme-les aussi si tu veux de la cohérence (ils ne lisent pas `navItems`).

### Réordonner

L'ordre d'affichage = **l'ordre du tableau `navItems`**. Déplace les objets. Rien d'autre.

### Ajouter un badge sur un autre onglet

Généralise la condition dans `app-sidebar.tsx`. Exemple : afficher le nombre d'équipements pour `/inventaire` :

```tsx
{/* en haut du fichier */}
import { devices } from '@/lib/data'
const offlineCount = devices.filter((d) => d.status === 'hors-ligne').length

{/* dans le .map, à la place (ou à côté) du bloc alertes */}
{item.href === '/inventaire' && offlineCount > 0 && (
  <span className="ml-auto rounded bg-warning/15 px-1.5 py-0.5 font-mono text-[10px] font-medium text-warning">
    {offlineCount}
  </span>
)}
```

### Ajouter un « sous-onglet » (accordéon)

Il n'y a pas de composant de menu déroulant. Le plus simple, sans dépendance : stocke l'état d'ouverture et rends une sous-liste.

```tsx
const [expanded, setExpanded] = useState<string | null>(null)

{/* item parent devient un bouton au lieu d'un Link */}
<button onClick={() => setExpanded(expanded === item.href ? null : item.href)}
  className="flex w-full items-center gap-3 rounded-md px-2.5 py-2 text-sm">
  <Icon className="size-4" />
  <span className="truncate">{item.label}</span>
  <ChevronDown className={cn('ml-auto size-3.5 transition-transform', expanded === item.href && 'rotate-180')} />
</button>
{expanded === item.href && (
  <ul className="ml-7 mt-0.5 flex flex-col gap-0.5 border-l border-sidebar-border pl-2">
    <li><Link href="/reseaux/vlan" className="block rounded px-2 py-1.5 text-xs hover:bg-sidebar-accent">VLAN</Link></li>
    <li><Link href="/reseaux/ipam" className="block rounded px-2 py-1.5 text-xs hover:bg-sidebar-accent">IPAM</Link></li>
  </ul>
)}
```

Note : si tu remplaces le `<Link>` par un `<button>`, l'onglet ne navigue plus. Pour naviguer **et** déplier, garde `Link` et ajoute un `onClick` qui ne fait que `preventDefault()` si la sous-liste est déjà ouverte — ou sépare le chevron en bouton dédié.

### Modifier les entrées « Système » (Paramètres / Support)

Les liens de cette section sont déclarés dans `systemNavItems` de `lib/navigation.ts` et affichés par `app-sidebar.tsx`. « Paramètres » ouvre `/parametres` ; « Support » reste pour l'instant un `<span>` inactif.

### Changer la carte utilisateur du bas

Dans `app-sidebar.tsx`, dernier bloc `<div className="border-t …">` : initiales `AM`, nom, rôle, point `bg-success`. C'est du texte statique — remplace-le par tes valeurs, ou par un objet `currentUser` dans `lib/data.ts` si tu veux le réutiliser ailleurs.

---

## 8. Les couleurs et le thème

Tout est dans **`app/globals.css`**. C'est le fichier le plus important pour personnaliser l'apparence. Sa structure, dans l'ordre :

```css
@import 'tailwindcss';
@import 'tw-animate-css';
@import 'shadcn/tailwind.css';

@custom-variant dark (&:is(.dark *));   /* le mode sombre = classe .dark sur <html> */

@theme inline {                         /* réexpose les variables CSS comme utilitaires Tailwind */
  --color-background: var(--background);
  /* … une ligne par couleur / rayon … */
  --radius-sm: calc(var(--radius) * 0.6);
  /* … */
}

:root { /* thème CLAIR : 34 variables */ }
.dark  { /* thème SOMBRE : mêmes noms, autres valeurs */ }

@layer base {
  * { @apply border-border outline-ring/50; }
  body { @apply bg-background text-foreground font-sans; }
}
```

### 8.1 Comment une classe comme `bg-card` existe

Le bloc `@theme inline` crée le pont :

```css
--color-card: var(--card);
```

Tailwind génère alors `bg-card`, `text-card`, `border-card`, etc., qui pointent vers `var(--card)` — laquelle change de valeur entre `:root` et `.dark`. **Tu ne modifies jamais `@theme inline` pour changer une couleur** : tu modifies les variables dans `:root` et `.dark`.

### 8.2 Le tableau des variables (ce que chaque chose colore)

| Variable | Où on la voit dans l'app |
| --- | --- |
| `--background` | fond général des pages, `<html>` |
| `--foreground` | texte courant |
| `--card` / `--card-foreground` | **toutes** les cartes, panneaux, tableaux (`.bg-card`) |
| `--popover` / `--popover-foreground` | fond du tooltip du graphique (`background: 'var(--popover)'`) |
| `--primary` / `--primary-foreground` | boutons par défaut, liens actifs, sous-réseaux, icônes actives, bits d'accent |
| `--secondary` / `--secondary-foreground` | bouton « Acquitter » (`variant="secondary"`) |
| `--muted` / `--muted-foreground` | textes secondaires, badges `kbd`, tags VLAN, pistes des jauges |
| `--accent` / `--accent-foreground` | survol des lignes/items (`hover:bg-accent`) |
| `--destructive` | hors-ligne, critiques, échecs, bouton Arrêter |
| `--success` | en ligne, DHCP actif, point « Connecté » |
| `--warning` | dégradé, majeures, saturations, sous-réseaux > 85 % |
| `--border`, `--input`, `--ring` | bordures, champs, anneau de focus |
| `--chart-1…5` | graphique de trafic + légende (1 = entrant, 2 = sortant) |
| `--radius` | rayon de base (0.5rem) ; dérivés sm→4xl |
| `--sidebar`, `--sidebar-foreground`, `--sidebar-accent(-foreground)`, `--sidebar-primary(-foreground)`, `--sidebar-border`, `--sidebar-ring` | la sidebar uniquement |

Important : **`--success` et `--warning` sont propres à ce projet** (ils ne font pas partie du jeu shadcn standard). Ils sont déclarés dans `@theme inline` → `bg-success`, `text-warning`, `bg-warning/10`, etc. Si tu ajoutes une nouvelle couleur sémantique, il faut **les deux** : la variable dans `:root`/`.dark` **et** la ligne `--color-xxx: var(--xxx)` dans `@theme inline`.

### 8.3 Comprendre `oklch(...)`

Les valeurs actuelles ressemblent à :

```css
--primary: oklch(0.55 0.11 205);
```

- 1ᵉʳ nombre = **clarté** 0→1 (0 = noir, 1 = blanc) ;
- 2ᵉ = **chroma / saturation** 0→~0.37 (0 = gris) ;
- 3ᵉ = **teinte** en degrés 0→360 (0/360 rouge, 60 jaune, 120 vert, 180 cyan, 240 bleu, 300 magenta).

Le thème actuel est **cyan/pétrole** (`205–200°`) sur des gris bleutés (`255°`). Pour changer d'identité, il suffit de changer la teinte partout où elle est utilisée, en gardant la logique clair/sombre.

Les valeurs de transparence s'écrivent `oklch(0.24 0.01 255 / 12%)` : ici, bordures à 12 % d'opacité. Garde cette forme pour les `--border`, `--input`, `--ring`.

### 8.4 Le mode sombre : mécanique exacte

1. `app/layout.tsx` rend `<ThemeScript />` dans `<head>`.
2. `theme-script.tsx` injecte un script **synchrone** qui lit `localStorage['netops-theme']`, sinon `prefers-color-scheme`, puis fait `document.documentElement.classList.toggle('dark', dark)` + `style.colorScheme`. Résultat : **pas de flash** clair→sombre au chargement. La clé est exportée : `THEME_STORAGE_KEY = 'netops-theme'`.
3. `theme-toggle.tsx` (client) lit la classe au montage (`useEffect`) — d'où l'état initial `null` qui rend l'icône Lune par défaut — puis, au clic, inverse la classe, met à jour `colorScheme` et écrit dans `localStorage` (avec `try/catch` pour la navigation privée).
4. `@custom-variant dark (&:is(.dark *))` fait que tout `dark:xxx` dans le JSX s'active quand un ancêtre a `.dark`. Comme la classe est sur `<html>`, c'est global.

**Ce qui doit rester cohérent quand tu changes le thème :**
- `:root` **et** `.dark` doivent avoir **exactement les mêmes noms de variables**.
- `viewport.themeColor` dans `layout.tsx` (`#f9fafb` / `#14161b`) doit correspondre aux fonds, sinon la barre du navigateur mobile jure.
- `--chart-1…5` : Recharts lit `var(--chart-1)` **directement**, donc les couleurs du graphique suivent automatiquement le thème.

---

## 9. Recettes de thème concrètes

### 9.1 Changer la couleur principale (ex. cyan → violet)

Dans `app/globals.css`, remplace les valeurs `--primary`, `--ring`, `--sidebar-primary`, `--sidebar-ring`, `--chart-1`, et les `*-foreground` associés. Exemple **violet** :

```css
/* :root (clair) */
--primary: oklch(0.52 0.22 300);
--primary-foreground: oklch(0.99 0.005 300);
--ring: oklch(0.52 0.22 300 / 45%);
--sidebar-primary: oklch(0.52 0.22 300);
--sidebar-primary-foreground: oklch(0.99 0.005 300);
--sidebar-ring: oklch(0.52 0.22 300 / 45%);
--chart-1: oklch(0.52 0.22 300);

/* .dark */
--primary: oklch(0.76 0.17 300);
--primary-foreground: oklch(0.17 0.03 300);
--ring: oklch(0.76 0.17 300 / 60%);
--sidebar-primary: oklch(0.76 0.17 300);
--sidebar-primary-foreground: oklch(0.17 0.03 300);
--sidebar-ring: oklch(0.76 0.17 300 / 60%);
--chart-1: oklch(0.76 0.17 300);
```

Puis mets `themeColor` en accord (facultatif mais recommandé) dans `layout.tsx`.

Teintes utiles : **vert émeraude** 160, **ambre/orange** 70, **rouge** 25, **bleu** 250, **violet** 300, **rose** 350.

### 9.2 Passer à un thème sombre par défaut

`theme-script.tsx` fait `var dark = stored ? stored === 'dark' : prefersDark`. Pour forcer le sombre à la première visite :

```js
var dark = stored ? stored === 'dark' : true;
```

### 9.3 Supprimer le choix utilisateur (thème figé)

Supprime `<ThemeToggle />` du header et `<ThemeScript />` du layout, puis retire `class="dark"`… Non : mets directement `className="dark"` sur `<html>` et supprime le `@custom-variant` n'est pas nécessaire. Le plus propre : garder `ThemeScript` mais forcer `dark = true`, et retirer le bouton.

### 9.4 Changer les rayons (angles plus ou moins arrondis)

Une seule variable pilote tout : `--radius: 0.5rem` dans `:root` (le `.dark` n'a pas à être modifié). Les utilitaires `rounded-sm/md/lg/xl/2xl/3xl/4xl` sont recalculés par `@theme inline`.

- look « carré / console » : `--radius: 0.25rem`
- look « arrondi / moderne » : `--radius: 0.875rem`
- `rounded-full` (pastilles, avatar) n'est pas affecté.

### 9.5 Changer les polices

Les polices viennent de `layout.tsx`. Exemple avec Inter + JetBrains Mono :

```ts
import { Inter, JetBrains_Mono } from 'next/font/google'
const sans = Inter({ subsets: ['latin'], variable: '--font-geist-sans' })
const mono = JetBrains_Mono({ subsets: ['latin'], variable: '--font-geist-mono' })
```

Astuce : garde **les mêmes noms de variables** (`--font-geist-sans` / `--font-geist-mono`) pour ne rien casser : `globals.css` les réexporte en `--font-sans` / `--font-mono`, et le graphique utilise `fontFamily: 'var(--font-geist-mono)'`. Si tu renommes, mets à jour `@theme inline` **et** `traffic-chart.tsx`.

Toutes les données chiffrées (CPU, IP, uptime, timestamps) sont en `font-mono` : c'est ce qui donne l'aspect console. Pour un rendu plus « doux », remplace `font-mono` par `font-sans` dans les tableaux, mais tu perdras l'alignement des colonnes de chiffres (`tabular-nums` aide).

### 9.6 Changer la largeur de la sidebar

Dans `app-sidebar.tsx` : `w-64` → `w-56` / `w-72` / `w-80`. Aucune autre valeur n'est couplée (le header est dans un flex, pas positionné en dur à 256px). Si tu passes sous `w-56`, les libellés longs seront tronqués plus tôt.

### 9.7 Changer la densité (compact ↔ aéré)

Les hauteurs sont répétées : header `h-14`, barre de marque `h-14`, boutons `h-7/h-8/h-9`, cellules `px-4 py-3`, en-têtes de tableau `py-2.5`. Pour compacter : `py-3` → `py-2`, `px-4` → `px-3`, `h-14` → `h-12`. Il n'y a pas de variable centrale de densité — c'est une modification multi-fichiers assumée.

### 9.8 Changer les fonds / ajouter un dégradé

`body` reçoit `bg-background`. Pour un fond dégradé, ajoute dans `@layer base` :

```css
body {
  @apply bg-background text-foreground font-sans;
  background-image: radial-gradient(60rem 40rem at 110% -10%, color-mix(in oklch, var(--primary) 12%, transparent), transparent);
  background-attachment: fixed;
}
```

Les cartes restent `bg-card` opaque : le dégradé ne se voit qu'entre elles.

---

## 10. Les composants partagés et leurs variantes

### 10.1 `<Button>` — `components/ui/button.tsx`

Construit avec `cva` + `@base-ui/react/button`. Variantes **`variant`** :

| Valeur | Apparence |
| --- | --- |
| `default` | fond `bg-primary`, texte `text-primary-foreground` |
| `outline` | fond `bg-background`, bordure, survol `bg-muted` |
| `secondary` | fond `bg-secondary` |
| `ghost` | transparent, survol `bg-muted` |
| `destructive` | rouge translucide (`bg-destructive/10 text-destructive`) |
| `link` | texte primaire souligné au survol |

Tailles **`size`** : `default` (h-8), `xs`, `sm` (h-7), `lg` (h-9), `icon` (32×32), `icon-xs`, `icon-sm`, `icon-lg`.

Les icônes lucide passées en enfant sont dimensionnées automatiquement par `[&_svg:not([class*='size-'])]:size-4` (et `size-3.5` en `sm`).

Usage réel : `<Button size="sm"><Plus /> Ajouter</Button>`.

**Ajouter une variante** : ajoute une clé dans `variants.variant` (ex. `success: 'bg-success text-white hover:bg-success/90'`) puis `variant="success"`. `VariantProps` la rend typée automatiquement.

### 10.2 `<PageHeader>` et `<Panel>` — `components/page-header.tsx`

`<PageHeader title description actions? />` : titre `text-2xl font-semibold`, description `text-sm text-muted-foreground`, `actions` alignées à droite sur `sm+`.

`<Panel title? description? action? className? >` : section `rounded-lg border bg-card`, en-tête optionnel avec `border-b px-4 py-3`, puis les `children` sans padding (chaque composant gère son `p-4`). Le `className` est concaténé en fin de chaîne, donc `mt-4` / `xl:col-span-2` écrasent correctement.

### 10.3 `<DeviceStatusBadge>`, `<SeverityBadge>`, `<UsageBar>` — `components/status-badge.tsx`

- `DeviceStatusBadge` : 4 états, chacun `{ label, className, dot }` dans `deviceStatusMap`. Pour changer la couleur d'un état, édite la map — pas les usages.
- `SeverityBadge` : 4 niveaux, `severityMap`, rendu en `uppercase font-mono`.
- `UsageBar` : `props { value, className }`. La couleur est **automatique selon le seuil** :
  ```ts
  const tone = value >= 85 ? 'bg-destructive' : value >= 70 ? 'bg-warning' : 'bg-primary'
  ```
  C'est ici que tu changes les seuils de « vert/orange/rouge » (aussi utilisés conceptuellement dans `/reseaux` pour « saturés ≥ 85 % »). La largeur est en style inline `width: ${value}%`.

### 10.4 `<StatCard>` — `components/dashboard/stat-card.tsx`

Props : `label, value, hint, icon, tone` avec `tone ∈ primary | success | warning | destructive` (objet `tones`). Pour un 5ᵉ ton : ajoute une clé dans `tones` et utilise-la.

---

## 11. Recettes pour modifier les pages et les tableaux

### 11.1 Ajouter / retirer une colonne dans l'inventaire des ordinateurs

Fichier : `components/inventory/inventory-table.tsx`. Trois endroits, **et un quatrième piège** :

1. `<th>` dans `<thead>` ;
2. `<td>` correspondant dans `<tbody>` ;
3. si la colonne est filtrable, ajoute le champ dans le tableau du filtre :
   ```ts
   [d.hostname, d.ip, d.vendor, d.model, d.site].some((v) => v.toLowerCase().includes(q))
   ```
4. le `colSpan={10}` de la ligne « Aucun ordinateur… » doit suivre le nombre de colonnes ;
5. `min-w-[960px]` sur `<table>` : augmente-le (ex. `min-w-[1080px]`) si tu ajoutes une colonne large, sinon les cellules se compriment.

### 11.2 Ajouter un filtre par site (inventaire)

```tsx
const sitesUniques = ['Tous', ...new Set(inventoryDevices.map((d) => d.site))]
const [site, setSite] = useState('Tous')

// dans useMemo, ajoute :
(site === 'Tous' || d.site === site) &&

// et le <select> dans la barre de filtres, avec dépendance [query, status, site]
```

Le `useMemo` **doit** recevoir la nouvelle dépendance, sinon le filtre ne se rafraîchit pas.

### 11.3 Ajouter une colonne/des champs dans les données

Ajoute le champ au type (`Device`), puis à chaque objet de `inventoryDevices` (et à `devices` si le tableau de bord l'utilise). TypeScript signalera chaque objet manquant — c'est volontaire (`strict: true`).

### 11.4 Changer le graphique de trafic

`components/dashboard/traffic-chart.tsx` :

- **Ajouter une série** : nouvelle `<Area>` + nouveau `<linearGradient id="fillX">` (l'`id` doit être unique) + entrée de légende + couleur `--chart-3`.
- **Changer le type** : `<AreaChart>` → `<LineChart>` / `<BarChart>` (adapter les enfants).
- **Changer la période** : `trafficData` est dans `lib/data.ts` (`Array.from({ length: 24 }…)`). Passe à 168 pour 7 jours, mais ajuste `interval={3}` sur `<XAxis>` (afficher 1 tick sur N) sinon les libellés se chevauchent.
- Le style du tooltip est en **inline style** avec `var(--popover)`, `var(--border)` : il suit le thème, ne le remplace pas par une couleur hexadécimale.
- `margin={{ left: -16 }}` sert à coller l'axe Y au bord ; `h-64` fixe la hauteur.

### 11.5 Ajouter une carte KPI au tableau de bord

Dans `app/page.tsx`, le conteneur est `grid-cols-1 sm:grid-cols-2 xl:grid-cols-4`. Si tu ajoutes une 5ᵉ carte, change la grille (`xl:grid-cols-5`, ou `2xl:grid-cols-5` pour garder 4 sur écran moyen). Calcule la valeur dans le corps du composant comme les autres (`online`, `avgCpu`, …).

### 11.6 Ajouter une page simple sans interactivité

Voir §7.1 : page serveur + `PageHeader` + `Panel`. C'est le modèle le plus rapide.

### 11.7 « Acquitter » une alerte : où intervenir

`components/alerts/alerts-list.tsx` : `const [items, setItems] = useState(initialAlerts)`. L'acquittement est purement local (**réinitialisé au rechargement**). La fonction `acknowledge` remplace l'objet, et « Tout acquitter » mappe sur toute la liste. Si tu veux persister : `localStorage` dans un `useEffect`, ou un appel API.

### 11.8 Ajouter un bouton qui fait quelque chose

`app/inventaire/page.tsx` contient déjà `<Button variant="outline">Exporter CSV</Button>` et `<Button>Ajouter</Button>` **sans handler**. Trois options :

- **Naviguer** vers une autre page : ce `<Button>` est basé sur base-ui et accepte la prop `render`. On peut donc le transformer en lien sans perdre le style :
  ```tsx
  <Button size="sm" nativeButton={false} render={<Link href="/inventaire/nouveau" />}>
    <Plus aria-hidden="true" /> Ajouter
  </Button>
  ```
- **Déclencher une action cliente** (export CSV, modale) : extrais une barre d'actions dans un fichier `'use client'` (`components/inventory/inventory-actions.tsx`) et rends-la dans la page serveur. Un `onClick` ne peut pas vivre dans une page serveur.
- **Laisser tel quel** : un `<button>` sans handler est inerte, ce qui est le comportement actuel.

---

## 12. Responsive : les breakpoints utilisés

Valeurs Tailwind v4 par défaut :

| Préfixe | Min-width | Utilisation dans le projet |
| --- | --- | --- |
| (rien) | 0 | mobile : sidebar en drawer, cartes empilées |
| `sm` | 640px | 2 colonnes de KPI, 4 colonnes d'alertes, checkbox masquée/affichée |
| `md` | 768px | sidebar sticky, header `md:px-8`, filtres en ligne |
| `lg` | 1024px | recherche du header visible, diagnostic en 2 colonnes (`lg:grid-cols-[280px_1fr]`), filtres de l'inventaire sur une ligne |
| `xl` | 1280px | tableau de bord en 4 colonnes puis 3 (`xl:grid-cols-3`) et 2 |

Les tableaux ne s'effondrent pas en cartes : ils scrollent horizontalement (`overflow-x-auto` + `min-w-[...]`). C'est un choix assumé ; si tu préfères des cartes sur mobile, c'est une modification de structure (rendre deux rendus conditionnels, ou dupliquer avec `hidden md:block` / `md:hidden`).

Textes tronqués : `truncate` + parent `min-w-0` (dans la sidebar et le header). Si tu retires `min-w-0`, le `truncate` cesse de fonctionner.

---

## 13. `cn()` : comment surcharger un style proprement

```ts
// lib/utils.ts
export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}
```

- `clsx` : accepte strings, tableaux, objets conditionnels.
- `tailwind-merge` : **résout les conflits** — `cn('p-4', 'p-2')` → `p-2`. Le **dernier gagne** pour une même propriété (padding, couleur de fond, taille de texte…), mais deux classes non conflictuelles (`p-4` + `mt-2`) sont conservées.

Usage typique : `<DeviceStatusBadge />` interne, `<Button className="w-full" />`, `<Panel className="mt-4" />`.

**Le piège** : `cn` ne détecte les conflits que si les classes sont littérales. `cn('bg-' + color)` ne sera pas fusionné correctement. Toujours des classes complètes.

---

## 14. Accessibilité : les conventions déjà en place

Respecte-les quand tu modifies, elles sont cohérentes dans tout le code :

- **Navigation** : `<nav aria-label>`, `aria-current={active ? 'page' : undefined}` sur les liens actifs.
- **Boutons d'état (filtres)** : `aria-pressed={…}` ; les outils de diagnostic utilisent `role="radio"` + `aria-checked` dans un `role="radiogroup"`.
- **Icônes décoratives** : `aria-hidden="true"` (lucide).
- **Labels d'input** : soit `<label>` englobant avec `<span className="sr-only">`, soit `<span>` visible dans le `<label>` (console de diagnostic).
- **Console** : `role="log"` + `aria-live="polite"`.
- **Jauges** : `role="progressbar"` + `aria-valuenow/min/max`.
- **Focus** : `focus-visible:ring-2 focus-visible:ring-ring` (ou `ring-3` pour les boutons).
- Un `<div>` cliquable (overlay de la sidebar) a `aria-hidden="true"` et un `onClick` ; le **vrai** bouton est le hamburger avec `aria-label`.

Règle : toute icône qui remplace un texte doit avoir un `aria-label` sur le bouton.

---

## 15. Pièges et bugs connus à corriger en priorité

Trois points réellement présents dans le code, à connaître avant de personnaliser :

1. **Faute de frappe dans la variante `outline` du bouton** — `components/ui/button.tsx`, chaîne de `variant.outline`, commence par `bordgiter-border ...`. Ce n'est pas une classe Tailwind valide : elle est ignorée, et comme la base impose `border-transparent`, les boutons `variant="outline"` s'affichent **sans bordure**. Correction : `border-border`. Cela concerne « Exporter CSV », « Exporter », le bouton corbeille du diagnostic, « Tout acquitter ».
2. **Badge d'alertes figé** — `openAlertCount` dans `app-sidebar.tsx` est calculé à l'import du module. Acquitter dans `/alertes` ne met pas la sidebar à jour. Solution durable : contexte React (`AlertsProvider`) ou store externe (`zustand`, ou `useSyncExternalStore`), et consommer le compteur dans la sidebar. Solution minimale : recalculer à chaque navigation ne suffit pas non plus (la sidebar ne se remonte pas) — il faut un état partagé.
3. **Point de notification permanent** — la cloche du header (`app-header.tsx`) affiche toujours `bg-destructive`, sans lien avec le nombre réel d'alertes non acquittées. À conditionner comme le badge.

Autres subtilités volontaires à ne pas « corriger » par erreur :

- `avgCpu` dans `app/page.tsx` divise par le nombre d'équipements non hors-ligne. Si **tous** sont hors-ligne, la division est `0/0` → `NaN` → affiché `NaN%`. Un garde-fou `|| 0` est une amélioration légitime.
- `diagnostic-console.tsx` construit des sorties **aléatoires** (`Math.random`) : c'est une simulation, pas un vrai ping. Le commentaire de code ne le dit pas, mais le README le précise.
- Le champ de recherche du header ne fait rien : c'est décoratif.
- « Support » n'est pas encore un lien. La page « Paramètres » reste une démonstration non persistée.

---

## 16. Brancher de vraies données (API) plus tard

L'architecture est déjà prête pour ça. Le seul point de couplage est que les composants **importent** `lib/data.ts` directement.

Deux stratégies :

**A. Remplacer la source** : garde les mêmes types, mais exporte des fonctions `async` (`getDevices()`, `getAlerts()`…). Les pages serveur (`app/page.tsx`, `app/reseaux/page.tsx`) peuvent alors faire `const devices = await getDevices()`. Les composants clients (`InventoryTable`, `AlertsList`, `AuditLog`) doivent recevoir les données en **props** au lieu de les importer, car un composant client ne peut pas `await`.

```tsx
// app/inventaire/page.tsx (serveur)
export default async function InventoryPage() {
  const devices = await getDevices()
  return <InventoryTable devices={devices} />
}
```

**B. Introduire une couche `hooks/`** (`useDevices()`) avec `fetch` + état de chargement, et garder les composants clients autonomes.

Dans les deux cas : ajoute des états `loading` / `error` (ou `loading.tsx` / `error.tsx` dans `app/`) et ne mets **jamais** de clé d'API dans un composant `'use client'` — elle finirait dans le bundle navigateur.

---

## 17. Workflow de travail et vérifications

```bash
cd infracontrol/frontend
npm install        # une fois
npm run dev        # http://localhost:3000, hot reload
npm run build      # VÉRIFICATION DE RÉFÉRENCE (typecheck + build)
npm run start      # sert le build de prod
```

Il n'y a pas de `npm run lint` ni de tests. Le typecheck est fait par `next build` (TypeScript `strict: true`). Donc :

> Après une modification non triviale, lance `npm run build`. Une erreur de type ou une page serveur qui utilise un hook s'y verront immédiatement.

Ordre de lecture recommandé pour une modification :

1. **Quel texte/donnée ?** → `lib/data.ts`
2. **Quel onglet/route ?** → `lib/navigation.ts` + `app/<route>/page.tsx`
3. **Quelle couleur/forme ?** → `app/globals.css`
4. **Quel bloc réutilisable ?** → `components/…`
5. **Un style local ?** → classes Tailwind dans le JSX concerné

---

## 18. Checklist avant chaque modification

- [ ] J'ai identifié si le fichier doit être **serveur** ou **client** (`useState`/`onClick`/`usePathname` ⇒ `'use client'`).
- [ ] Je n'ai pas touché à `@theme inline` pour changer une couleur : j'ai modifié les variables dans `:root` **et** `.dark`.
- [ ] Si j'ai ajouté une couleur sémantique, j'ai ajouté **la variable** et **la ligne `--color-…`** dans `@theme inline`.
- [ ] Si j'ai changé un libellé d'état, j'ai mis à jour `status-badge.tsx` **et** les `<option>` concernées.
- [ ] Si j'ai ajouté une colonne, j'ai mis à jour le `colSpan` et le `min-w-[…]`.
- [ ] Si j'ai ajouté un filtre, je l'ai ajouté aux **dépendances** du `useMemo`.
- [ ] Un nouveau `NavItem` a bien été **ajouté dans l'ordre voulu** et son icône est **importée**.
- [ ] Les icônes porteuses de sens ont un `aria-label` ou un texte `sr-only`.
- [ ] `npm run build` passe.

---

## Lexique express

| Terme | Sens ici |
| --- | --- |
| **Token / variable de design** | Une variable CSS (`--primary`) qui colore toute l'app via `@theme inline`. |
| **`bg-card`** | Utilitaire généré par Tailwind à partir de `--color-card` → `var(--card)`. |
| **RSC** | React Server Component : rendu serveur, pas de hooks, pas de bundle envoyé. |
| **Hydratation** | Le moment où React « reprend » le HTML rendu côté serveur ; c'est pourquoi `ThemeScript` doit agir avant. |
| **Drawer** | La sidebar en panneau coulissant sur mobile (`-translate-x-full` ↔ `translate-x-0`). |
| **Panel** | La carte avec en-tête optionnel (`components/page-header.tsx`). |
| **Tone** | Le nom du jeu de couleurs d'une carte KPI (`primary/success/warning/destructive`). |

---

*Ce document décrit le frontend tel qu'il est dans `infracontrol/frontend/`. Les chemins sont relatifs à ce dossier.*
