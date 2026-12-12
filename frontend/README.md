# Infracontrol

Interface frontend d'administration réseau construite avec **Next.js**, **React**, **TypeScript**, **Tailwind CSS** et **Recharts**.

## Fonctionnement du frontend

L'application propose une console de supervision réseau avec une navigation latérale persistante. Les données métier de démonstration ont été retirées ; les pages affichent un état d'attente jusqu'à la connexion de l'API :

- **Tableau de bord** : emplacements pour la disponibilité, les alertes, le CPU, le trafic réseau et l'état des sites.
- **Connexion** : page préparée, en attente du service d'authentification.
- **Paramètres** : sections de supervision, notifications et sites, en attente de l'API.
- **Inventaire des ordinateurs** : tableau et filtres prêts à recevoir les ordinateurs du backend.
- **Outils de diagnostic** : page en attente du service de diagnostic.
- **Gestion des réseaux** : VLAN, sous-réseaux, passerelles, DHCP et utilisation des adresses IP.
- **Alertes** : affichage en attente des données du backend.
- **Journal d'Audit** : affichage en attente des données du backend.

La navigation utilise l'App Router de Next.js. Les pages sont organisées dans `app/`, tandis que les composants réutilisables se trouvent dans `components/`. `lib/data.ts` ne contient que les types d'interface ; aucun appel API n'est configuré dans ce dépôt. Le contrat du backend et sa méthode d'authentification restent nécessaires avant de brancher les données.

## Prérequis

- Node.js 20 ou supérieur
- npm

## Installation

Depuis la racine du projet :

```bash
npm install
```

## Démarrer en développement

```bash
npm run dev
```

Ouvrez ensuite [http://localhost:3000](http://localhost:3000) dans votre navigateur.

## Scripts disponibles

| Commande | Description |
| --- | --- |
| `npm run dev` | Lance le serveur Next.js en mode développement |
| `npm run build` | Génère le build de production |
| `npm run start` | Démarre l'application compilée en production |

## Structure principale

```text
app/
├── page.tsx                 # Tableau de bord
├── connexion/page.tsx       # Page de connexion
├── parametres/page.tsx      # Paramètres de supervision
├── inventaire/page.tsx      # Inventaire des ordinateurs
├── diagnostic/page.tsx      # Outils de diagnostic
├── reseaux/page.tsx         # Gestion des réseaux
├── alertes/page.tsx         # Alertes
└── audit/page.tsx           # Journal d'audit
components/
├── app-header.tsx           # En-tête global
├── app-sidebar.tsx          # Navigation latérale responsive
├── settings/                # Vue d'attente des paramètres backend
├── dashboard/               # Cartes et états du tableau de bord
├── inventory/               # Tableau des équipements
├── diagnostic/              # Console de diagnostic
├── alerts/                  # Liste et actions sur les alertes
└── audit/                   # Tableau du journal d'audit
lib/
├── data.ts                  # Types d'interface (sans données métier)
├── navigation.ts            # Configuration des modules
└── utils.ts                 # Utilitaires partagés
```

## Ajouter une nouvelle fonctionnalité

1. Ajoutez ou modifiez les données et types dans `lib/data.ts` si nécessaire.
2. Créez la page dans `app/<module>/page.tsx`.
3. Ajoutez les composants spécifiques dans `components/<module>/`.
4. Ajoutez le module dans `lib/navigation.ts` pour le rendre visible dans la Sidebar.
5. Utilisez les composants UI existants dans `components/ui/` et les tokens définis dans `app/globals.css`.

## Guide de personnalisation

Pour modifier le frontend ligne par ligne (onglets, filtres, colonnes, couleurs, thème, polices), consultez **[docs/GUIDE-FRONTEND.md](docs/GUIDE-FRONTEND.md)**.

## Notes

- Le thème est configuré en mode sombre avec des couleurs accessibles et des indicateurs d'état sémantiques.
- Les interactions de filtrage, d'acquittement et de diagnostic sont gérées côté client avec React.
- Aucune donnée métier n'est persistée pour le moment : les actions sont réinitialisées au rechargement de la page.