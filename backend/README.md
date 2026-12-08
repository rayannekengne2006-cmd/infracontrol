# Infracontrol — Backend

Backend de la plateforme **Infracontrol**, développée pour la supervision et la surveillance des machines informatiques.

Le backend expose une API REST permettant au frontend et aux agents de communiquer avec le serveur central. Il assure notamment la gestion des données, la communication avec PostgreSQL et le traitement des fonctionnalités de supervision.

---

## 1. Technologies utilisées

| Technologie | Utilisation |
|---|---|
| Go (Golang) | Langage de programmation |
| Gin | Framework HTTP et API REST |
| PostgreSQL 18 | Système de gestion de base de données |
| pgx/v5 | Communication avec PostgreSQL |
| pgxpool | Gestion du pool de connexions |
| godotenv | Chargement des variables d'environnement |

### Dépendances Go

- `github.com/gin-gonic/gin`
- `github.com/jackc/pgx/v5`
- `github.com/joho/godotenv`

---

## 2. Prérequis

Avant de démarrer le backend, il faut disposer de :

- Go installé sur la machine.
- PostgreSQL installé et fonctionnel.
- Git.
- Visual Studio Code ou un autre éditeur.
- Le dépôt Infracontrol récupéré localement.

Vérifier les installations :

```bash
go version
```

```bash
psql --version
```

---

## 3. Structure du projet

L'organisation actuelle du backend est la suivante :

```text
backend/
│
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   │
│   ├── config/
│   │   └── config.go
│   │
│   ├── database/
│   │   └── databas.go
│   │
│   ├── handlers/
│   │
│   └── routes/
│       └── routes.go
│
├── .env
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

### Description des dossiers

| Élément | Responsabilité |
|---|---|
| `cmd/api` | Point d'entrée de l'application |
| `internal/config` | Chargement de la configuration |
| `internal/database` | Connexion à PostgreSQL |
| `internal/handlers` | Traitement des requêtes HTTP |
| `internal/routes` | Déclaration des routes API |
| `.env` | Variables d'environnement |
| `go.mod` | Dépendances du projet |
| `go.sum` | Vérification des dépendances |

Cette structure pourra évoluer au fur et à mesure du développement.

---

## 4. Récupération du projet

Cloner le dépôt :

```bash
git clone URL_DU_DEPOT
```

Entrer dans le dossier du backend :

```bash
cd infracontrol/backend
```

**Important :** les commandes Go doivent être exécutées depuis le dossier `backend`, là où se trouve le fichier `go.mod`.

---

## 5. Installation des dépendances

Installer les dépendances :

```bash
go mod download
```

Vérifier les dépendances :

```bash
go mod tidy
```

La commande `go mod tidy` permet de synchroniser les dépendances déclarées avec les imports utilisés dans le code.

---

## 6. Configuration de PostgreSQL

### 6.1. Créer la base de données

Ouvrir PostgreSQL :

```bash
psql -U postgres
```

Créer la base :

```sql
CREATE DATABASE infracontrol;
```

Se connecter à la base :

```sql
\c infracontrol
```

### 6.2. Exécuter les migrations SQL

Le projet dispose d'un dossier de migrations contenant notamment :

```text
Database/
└── migrations/
    ├── 001_init_schema_up.sql
    └── 001_init_schema_down.sql
```

Depuis le terminal, à la racine du dépôt :

```bash
psql -U postgres -d infracontrol -f Database/migrations/001_init_schema_up.sql
```

Cette migration permet de créer les tables nécessaires au fonctionnement de la plateforme.

Les tables prévues sont :

| Table | Description |
|---|---|
| `users` | Gestion du compte administrateur |
| `machines` | Inventaire des machines |
| `agents` | Gestion des agents |
| `metrics` | Stockage des métriques |
| `alerts` | Gestion des alertes |
| `events` | Enregistrement des événements |
| `audit_logs` | Journalisation des actions |
| `remote_commands` | Gestion des commandes distantes |

Pour vérifier la création des tables :

```sql
\dt
```

---

## 7. Configuration du fichier .env

À la racine du dossier `backend`, créer un fichier nommé `.env`.

Contenu :

```env
# Application
APP_ENV=development
SERVER_PORT=8080
GIN_MODE=debug

# PostgreSQL
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=VOTRE_MOT_DE_PASSE
DB_NAME=infracontrol
DB_SSLMODE=disable
```

Remplacer `VOTRE_MOT_DE_PASSE` par le mot de passe configuré lors de l'installation de PostgreSQL.

### Sécurité

Le fichier `.env` contient des informations sensibles.

Il doit être ignoré par Git :

```gitignore
.env
```

Ne jamais publier les identifiants PostgreSQL sur GitHub.

Chaque développeur doit configurer son propre fichier `.env` en fonction de son installation locale.

---

## 8. Démarrage du backend

Après avoir configuré PostgreSQL et le fichier `.env`, démarrer le serveur.

Depuis le dossier `backend` :

```bash
go run ./cmd/api
```

Si tout fonctionne correctement, le terminal doit afficher un résultat similaire à :

```text
Connexion PostgreSQL réussie !
Infracontrol démarre sur le port : 8080
Listening and serving HTTP on :8080
```

Le serveur est alors accessible à l'adresse :

```text
http://localhost:8080
```

Pour arrêter le serveur :

```text
Ctrl + C
```

---

## 9. Tester l'API

Une première route est disponible pour vérifier le fonctionnement du backend.

### Health Check

**Endpoint :**

```http
GET /api/v1/health
```

**URL complète :**

```text
http://localhost:8080/api/v1/health
```

Cette route permet de vérifier que le serveur Gin répond correctement.

Une réponse HTTP `200 OK` confirme que la route fonctionne.

---

## 10. État actuel du développement

### Fonctionnalités opérationnelles

- [x] Initialisation du projet Go.
- [x] Configuration du serveur Gin.
- [x] Configuration des variables d'environnement.
- [x] Connexion à PostgreSQL.
- [x] Intégration de pgx/v5.
- [x] Gestion du pool de connexions avec pgxpool.
- [x] Vérification de la connexion avec Ping.
- [x] Création de la route Health Check.

### Fonctionnalités à développer

- [ ] Authentification de l'administrateur.
- [ ] Hachage des mots de passe.
- [ ] Génération et vérification des tokens JWT.
- [ ] Middleware de protection des routes.
- [ ] Gestion des machines (CRUD).
- [ ] Gestion des agents.
- [ ] Communication entre les agents et le serveur.
- [ ] Supervision des machines.
- [ ] Vérification de disponibilité par Ping.
- [ ] Collecte des métriques CPU, RAM et batterie.
- [ ] Gestion des alertes.
- [ ] Gestion des événements.
- [ ] Journalisation et audit.
- [ ] Gestion des commandes à distance.
- [ ] Tests et documentation complète de l'API.

**Remarque :** Infracontrol est prévu pour fonctionner avec un seul compte administrateur. Il n'est donc pas prévu de système d'inscription publique ni de gestion complexe de plusieurs rôles.

---

## 11. Architecture de communication prévue

```text
              FRONTEND
                  |
                  |
               API REST
                  |
                  v
          BACKEND INFRACONTROL
                  |
       +----------+----------+
       |          |          |
       v          v          v
 AUTHENTIFICATION MACHINES  MONITORING
       |          |          |
       +----------+----------+
                  |
                  v
              PostgreSQL
                  ^
                  |
             AGENTS
                  |
          MACHINES SURVEILLÉES
```

Le backend centralisera les informations envoyées par les agents et permettra au frontend de consulter les données de supervision.

---

## 12. Bonnes pratiques de développement

Pour contribuer au backend :

1. Travailler dans une branche Git dédiée.
2. Respecter la structure des dossiers.
3. Séparer les handlers, les services et les repositories à mesure que le projet évolue.
4. Utiliser pgx pour les interactions avec PostgreSQL.
5. Utiliser des requêtes SQL paramétrées.
6. Ne jamais publier le fichier `.env`.
7. Tester les routes après chaque nouvelle fonctionnalité.
8. Documenter les nouveaux endpoints API.
9. Ne pas modifier les migrations existantes sans coordination avec l'équipe.

---

## 13. Commandes utiles

| Commande | Utilité |
|---|---|
| `go version` | Vérifier la version de Go |
| `go mod download` | Télécharger les dépendances |
| `go mod tidy` | Synchroniser les dépendances |
| `go run ./cmd/api` | Démarrer le serveur |
| `go build ./...` | Compiler les packages |
| `go test ./...` | Exécuter les tests |
| `psql -U postgres` | Ouvrir PostgreSQL |
| `\dt` | Afficher les tables |
| `\q` | Quitter PostgreSQL |

---

**Projet :** Infracontrol  
**Composant :** Backend API  
**Langage :** Go  
**Framework :** Gin  
**Base de données :** PostgreSQL  
**Accès à la base :** pgx/v5  
**Port de développement :** 8080