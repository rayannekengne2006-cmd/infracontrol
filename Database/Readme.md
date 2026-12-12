# Base de données Infracontrol

Ce dossier contient le service PostgreSQL du projet, sa migration initiale et
les scripts SQL de démonstration. Aucun backend n'est encore présent ; les
services applicatifs pourront se connecter au service `postgres` sur le port
`5432` lorsqu'ils seront ajoutés au même réseau Docker Compose.

## Démarrage local

Depuis ce dossier :

```bash
docker compose up -d
docker compose ps
```

La base est disponible depuis la machine hôte sur `localhost:5433` et pgAdmin
sur `http://localhost:5050`. Le port interne PostgreSQL reste `5432`. Par
défaut, les identifiants locaux sont :

| Service | Identifiant | Mot de passe |
|---|---|---|
| PostgreSQL | `admin_supptic` | `infracontrol_dev_password` |
| pgAdmin | `admin@example.com` | `infracontrol_pgadmin_dev` |

Ces valeurs par défaut sont réservées au développement local. Pour les changer,
définissez `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`,
`PGADMIN_DEFAULT_EMAIL` et `PGADMIN_DEFAULT_PASSWORD` dans l'environnement
avant de lancer Compose. Les ports hôte peuvent être changés avec
`POSTGRES_PORT` et `PGADMIN_PORT`.

Dans pgAdmin, enregistrez un serveur avec `postgres` comme hôte et `5432` comme
port, puis les identifiants PostgreSQL ci-dessus. Depuis un outil lancé
directement sur la machine hôte, utilisez `localhost:5433`.

## Initialisation

Lors de la première création du volume, l'image PostgreSQL exécute dans l'ordre
la migration `migrations/001_init_schema_up.sql`, puis les scripts présents
dans `seeds/`. Ces scripts ne sont pas rejoués si le volume `pgdata` existe
déjà. Après modification du schéma ou des seeds, il faut appliquer la migration
manuellement ou réinitialiser explicitement le volume de développement.

Pour arrêter les services sans supprimer les données :

```bash
docker compose down
```

La suppression des données est volontairement distincte :

```bash
docker compose down --volumes
```

Cette dernière commande efface définitivement le contenu local de la base.