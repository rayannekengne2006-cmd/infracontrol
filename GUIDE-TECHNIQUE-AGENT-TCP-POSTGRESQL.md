# Guide technique — Agent multiplateforme, TCP/TLS et PostgreSQL

Ce guide décrit le trajet d'une machine supervisée depuis l'agent Windows,
macOS ou Ubuntu/Linux
jusqu'à la base PostgreSQL, puis la consultation des données par le frontend.
L'agent ne se connecte jamais directement à PostgreSQL : seul le backend possède
les identifiants de base de données.

## 1. Architecture générale

```text
┌──────────────────────┐       TCP + TLS 1.2+        ┌────────────────────────┐
│ PC Windows/macOS/Linux│ ──────────────────────────> │ Backend Infracontrol   │
│                      │       port 9090             │ Listener agenttcp      │
│ agent.exe            │                             │                        │
│ - identité/token     │                             │ handlers PostgreSQL    │
│ - collecte batterie  │                             └───────────┬────────────┘
└──────────────────────┘                                         │ SQL
                                                                  v
                                                     ┌────────────────────────┐
                                                     │ PostgreSQL             │
                                                     │ machines / agents      │
                                                     │ metrics                │
                                                     └───────────┬────────────┘
                                                                 │
                                              API REST + JWT     │
                                                                 v
                                                     ┌────────────────────────┐
                                                     │ Frontend Next.js       │
                                                     │ inventaire / batterie  │
                                                     └────────────────────────┘
```

Il y a deux connexions distinctes :

| Liaison | Port par défaut | Utilisateur | Usage |
|---|---:|---|---|
| Agent → backend | TCP/TLS `9090` | Agent Windows/macOS/Linux | Enrôlement et envoi de batterie |
| Frontend → backend | HTTP `8080` en développement | Administrateur avec JWT | Lecture de l'inventaire et des mesures |
| Backend → PostgreSQL | `5432` par défaut | Backend uniquement | Persistance des données |

Le PC client n'a besoin ni d'un accès PostgreSQL, ni d'un compte PostgreSQL,
ni de `psql`. Il doit seulement pouvoir joindre le backend sur le port TCP `9090`.

## 2. Configuration du listener backend

Le backend charge les paramètres depuis `backend\.env`. Les trois paramètres
suivants activent le service TCP des agents :

```env
AGENT_TCP_ADDR=:9090
AGENT_TLS_CERT_FILE=certs\agent-server.crt
AGENT_TLS_KEY_FILE=certs\agent-server.key
```

`AGENT_TCP_ADDR=:9090` demande au backend d'écouter sur le port 9090 de ses
interfaces réseau. Le serveur TLS charge le certificat et la clé privée avec
`tls.LoadX509KeyPair`, puis accepte les connexions avec TLS 1.2 au minimum.
Si les paramètres sont absents, le listener agent reste désactivé.

Le backend doit également démarrer avec une connexion PostgreSQL valide. Au
démarrage, il journalise notamment la connexion à PostgreSQL et l'activation du
listener. La configuration de la base se trouve dans `backend\.env`; ne partage
pas ce fichier, car il peut contenir des mots de passe et des clés secrètes.

La migration des identifiants des agents ajoute leur empreinte de token et les
index d'unicité :

```powershell
psql -U postgres -d infracontrol -f Database\migrations\002_agent_credentials_up.sql
```

Les scripts de schéma se trouvent dans `Database\migrations\`.

## 3. Identité locale de l'agent

Au premier lancement, l'agent :

1. génère un UUID pour `agent_id`;
2. génère un token aléatoire distinct pour cette installation;
3. conserve ces valeurs dans le répertoire cache de l'utilisateur (via
   `os.UserCacheDir`) :
   - Windows : `%LOCALAPPDATA%\Infracontrol\agent.json`;
   - macOS : `~/Library/Caches/Infracontrol/agent.json`;
   - Linux : `~/.cache/Infracontrol/agent.json`.

Aux lancements suivants, il relit et réutilise la même identité. Le fichier
contient le token en clair : protège-le et ne le partage pas. Ne copie pas
`agent.json` d'un PC vers un autre : chaque machine doit avoir sa propre
identité. Ne supprime pas ce fichier sans raison; sa suppression entraîne la
création d'un nouvel agent au prochain lancement.

Le token est envoyé au backend sous TLS. Le backend ne le conserve pas en clair :
il calcule une empreinte SHA-256 et la compare à chaque rapport.

## 4. Liaison TCP/TLS et protocole

### 4.1 Établissement de la liaison

L'agent ouvre une connexion TCP sortante vers l'adresse compilée dans le binaire,
puis démarre TLS. Le client exige TLS 1.2 ou supérieur et vérifie le certificat
du serveur :

- `backend\cmd\agent\embedded.go` contient l'adresse du serveur et intègre le
  certificat d'autorité depuis `backend\cmd\agent\server-ca.pem`;
- l'adresse utilisée doit correspondre à un nom DNS ou une IP présent dans les
  SAN (`Subject Alternative Name`) du certificat;
- pour un certificat privé, le certificat CA correspondant doit être embarqué
  dans `server-ca.pem` avant la compilation;
- la clé privée du serveur reste sur le backend et ne doit jamais être copiée
  sur les PC clients.

Le client utilise des délais d'attente réseau afin de ne pas rester bloqué
indéfiniment. Chaque enrôlement ou mesure est envoyé dans une nouvelle connexion
TCP/TLS; la connexion n'est pas maintenue ouverte entre deux mesures.

### 4.2 Encadrement des messages

Les messages applicatifs utilisent un format simple :

```text
+-----------------------------+-----------------------------+
| longueur : 4 octets, réseau | charge utile JSON           |
| entier non signé big-endian | longueur maximum : 4096     |
+-----------------------------+-----------------------------+
```

Le préfixe de longueur permet au serveur de savoir exactement combien d'octets
JSON lire sur le flux TCP. TCP est un flux d'octets et ne préserve pas, à lui
seul, les limites des messages. Le serveur rejette notamment les tailles
invalides, le JSON invalide, les champs inconnus et les versions de protocole
non prises en charge.

### 4.3 Enrôlement

Au démarrage, l'agent lit le nom de la machine avec `os.Hostname()` et transmet
un message de ce type :

```json
{
  "version": 1,
  "type": "enroll",
  "agent_id": "<UUID propre à cette installation>",
  "token": "<token propre à cette installation>",
  "hostname": "<nom Windows>"
}
```

Le token réel n'est pas montré dans ce document. Le serveur vérifie la version,
le format de l'identité, le token et le nom d'hôte. Une réponse positive ressemble
à ceci :

```json
{"ok":true}
```

Le serveur rejette l'enrôlement si l'identité existe déjà avec un token
différent ou si l'agent existant a été révoqué.

### 4.4 Envoi de la batterie

Après l'enrôlement, l'agent lit le niveau de batterie avec l'interface native
du système : Windows utilise `GetSystemPowerStatus`, macOS exécute
`pmset -g batt`, et Linux lit la capacité dans
`/sys/class/power_supply/*/capacity`, avec `energy_now`/`energy_full` ou
`charge_now`/`charge_full` en solution de repli. Il envoie une mesure
immédiatement, puis répète la collecte toutes les 60 secondes :

```json
{
  "version": 1,
  "type": "battery",
  "agent_id": "<UUID propre à cette installation>",
  "token": "<token propre à cette installation>",
  "battery_percent": 82
}
```

Le serveur valide que la mesure est comprise entre 0 et 100. Sur un PC sans
batterie, l'agent s'enrôle quand même, reste lancé et journalise que la mesure
est indisponible; aucune ligne de mesure batterie n'est alors écrite.
Comme aucun message périodique n'est envoyé sans batterie, `last_seen_at` reflète
alors le dernier enrôlement, pas un heartbeat continu. Le protocole actuel ne
contient pas de message heartbeat séparé.

## 5. Comment le backend écrit dans PostgreSQL

Le lien TCP/TLS se termine dans le listener de `backend\internal\agenttcp`.
Celui-ci valide le message, calcule l'empreinte SHA-256 du token et appelle
`PostgresRecorder`, qui utilise le pool PostgreSQL du backend.

### 5.1 Premier enrôlement

Dans une transaction, `PostgresRecorder.Enroll` :

1. recherche l'agent par son UUID (`SELECT ... FOR UPDATE`);
2. s'il n'existe pas, insère une ligne dans `machines` avec le nom d'hôte;
3. insère une ligne dans `agents` liée à cette machine, avec le statut
   `approved`, la date d'approbation, `last_seen_at` et l'empreinte du token;
4. valide la transaction.

L'enrôlement est automatique dans la version actuelle : un client qui peut
atteindre le port 9090 peut demander à s'enrôler. Il faut donc restreindre ce
port au réseau de confiance et ne pas l'exposer à Internet.

Pour une identité déjà connue, le backend exige que le token corresponde et que
le statut soit `approved`. Il met ensuite à jour le nom d'hôte et
`last_seen_at`.

### 5.2 Écriture d'une mesure

Pour chaque mesure, `PostgresRecorder.RecordBattery` vérifie simultanément
l'identifiant de l'agent, son empreinte de token et son statut `approved`.
Si l'identité est valide, une opération SQL :

1. met à jour `agents.last_seen_at`;
2. insère dans `metrics` une ligne avec `metric_type = 'battery'`, la valeur
   numérique, l'heure de collecte et l'unité `%`.

Si l'identifiant ou le token est incorrect, aucune mesure n'est insérée et le
serveur répond par une erreur d'autorisation.

L'agent ne possède donc aucun identifiant de base de données et n'envoie pas de
requête SQL. Le backend est l'unique composant qui écrit dans PostgreSQL.

## 6. Comment les données arrivent dans l'interface

### Inventaire

À l'ouverture de l'inventaire, le frontend appelle l'API protégée :

```http
GET /api/v1/machines?limit=100&offset=0
Authorization: Bearer <JWT administrateur>
```

Depuis un autre PC, le frontend utilise par défaut le nom d'hôte/IP affiché dans
la barre d'adresse avec le port `8080`. `NEXT_PUBLIC_API_URL` peut remplacer
cette valeur. Le backend accepte les origines de développement locales et une
origine frontend sur le même hôte au port `3000`. Le serveur Next en mode
développement doit aussi autoriser l'IP de l'hôte dans `allowedDevOrigins`;
redémarrer `npm run dev` après une modification de cette liste.

L'API lit la table `machines`. Un enrôlement agent crée cette ligne
automatiquement; le frontend l'affiche après le chargement ou après
**Actualiser**. Le formulaire **Ajouter un ordinateur** utilise aussi
`POST /api/v1/machines`, mais avec le JWT de l'administrateur.

Pour l'agent batterie actuel, la base ne reçoit pas encore de mesures CPU,
mémoire, site ou uptime. Ces colonnes restent donc indisponibles dans l'affichage
plutôt que de présenter des valeurs inventées.

### Batterie

Le frontend appelle l'endpoint protégé :

```http
GET /api/v1/metrics/battery
Authorization: Bearer <JWT administrateur>
```

Le handler joint `machines`, `agents` et `metrics`, puis retourne la dernière
mesure de batterie connue pour chaque machine ayant un agent approuvé et une
mesure enregistrée.

## 7. Vérifier l'enrôlement et les écritures

### Depuis l'agent et le backend

Dans la console de l'agent, les messages utiles sont :

```text
Agent batterie démarré ; serveur <adresse>, envoi toutes les 60s.
Agent enrôlé.
Niveau de batterie transmis : <valeur>%.
```

Le backend doit journaliser une connexion PostgreSQL réussie et l'adresse du
listener TCP/TLS. Pour tester la joignabilité réseau depuis un autre PC Windows :

```powershell
Test-NetConnection <IP-ou-nom-du-backend> -Port 9090
```

`TcpTestSucceeded : True` confirme l'accès TCP au port, mais ne vérifie pas à lui
seul la validation TLS ni l'écriture PostgreSQL.

### Depuis PostgreSQL

Ouvrir une session :

```powershell
psql -U postgres -d infracontrol
```

Vérifier l'enrôlement et le dernier contact :

```sql
SELECT
    m.id AS machine_id,
    m.hostname,
    a.id AS agent_id,
    a.status,
    a.registered_at,
    a.last_seen_at
FROM agents AS a
JOIN machines AS m ON m.id = a.machine_id
ORDER BY a.last_seen_at DESC NULLS LAST;
```

Vérifier les dernières mesures batterie :

```sql
SELECT
    m.hostname,
    metric.value AS battery_percent,
    metric.unit,
    metric.timestamp
FROM metrics AS metric
JOIN agents AS a ON a.id = metric.agent_id
JOIN machines AS m ON m.id = a.machine_id
WHERE metric.metric_type = 'battery'
ORDER BY metric.timestamp DESC
LIMIT 20;
```

Un agent peut être correctement enrôlé sans ligne dans `metrics` si la machine
n'a pas de batterie. Dans ce cas, vérifie `machines` et `agents` plutôt que
d'attendre une mesure batterie.

## 8. Compilation et déploiement sur un autre PC

Chaque binaire doit être compilé pour le système d'exploitation et l'architecture
cibles. L'adresse du serveur est intégrée au binaire et n'est pas découverte
automatiquement. Depuis `backend`, compiler par exemple :

```sh
# macOS Apple Silicon ou Intel (remplacer arm64 par amd64 pour Intel)
GOOS=darwin GOARCH=arm64 go build -ldflags "-X main.serverAddress=<IP-ou-nom-DNS-du-backend>:9090" -o infracontrol-agent ./cmd/agent

# Ubuntu/Linux x64
GOOS=linux GOARCH=amd64 go build -ldflags "-X main.serverAddress=<IP-ou-nom-DNS-du-backend>:9090" -o infracontrol-agent ./cmd/agent
```

Depuis PowerShell sous Windows, définir les variables d'environnement avant la
compilation croisée :

```powershell
# macOS Apple Silicon
$env:GOOS = "darwin"; $env:GOARCH = "arm64"
go build -ldflags "-X main.serverAddress=<IP-ou-nom-DNS-du-backend>:9090" -o infracontrol-agent .\cmd\agent

# Ubuntu/Linux x64
$env:GOOS = "linux"; $env:GOARCH = "amd64"
go build -ldflags "-X main.serverAddress=<IP-ou-nom-DNS-du-backend>:9090" -o infracontrol-agent .\cmd\agent

Remove-Item Env:GOOS, Env:GOARCH
```

Pour produire l'agent Windows x64 nativement depuis PowerShell :

```powershell
$env:GOOS = "windows"; $env:GOARCH = "amd64"
go build -ldflags "-X main.serverAddress=<IP-ou-nom-DNS-du-backend>:9090" -o infracontrol-agent.exe .\cmd\agent
Remove-Item Env:GOOS, Env:GOARCH
```

Utiliser une adresse qui :

1. est joignable depuis les PC clients;
2. correspond à un SAN du certificat présenté par le listener;
3. correspond au certificat CA embarqué dans `cmd\agent\server-ca.pem`.

Sur le backend, autoriser les connexions entrantes TCP sur 9090 uniquement
depuis les réseaux clients de confiance. Sur le PC client, lancer le binaire
correspondant au système (`infracontrol-agent.exe` sur Windows,
`./infracontrol-agent` sur macOS/Linux) avec le compte utilisateur concerné et
laisser le processus tourner. Sur Ubuntu, ajouter `chmod +x infracontrol-agent`
si nécessaire. Le programme s'exécute au premier plan; son installation comme
service système n'est pas implémentée.

Ne pas exposer le port TCP 9090 sur Internet : l'enrôlement automatique n'exige
pas de validation humaine dans la version actuelle. Pour un autre réseau, utiliser
un VPN ou une adresse interne routable, puis vérifier/régénérer le certificat et
recompiler l'agent si le SAN ou l'adresse du backend change.

## 9. Configuration observée pour ce dépôt

Au 12 décembre 2026, la configuration réseau Windows vérifiée était :

- PC backend sur le Wi-Fi/partage du téléphone : `10.144.13.25/24`;
- listener TCP/TLS en écoute sur `:9090`;
- certificat serveur et CA embarqué contenant l'IP `10.144.13.25` dans ses SAN;
- certificat valide jusqu'au 12 décembre 2027;
- binaire `backend\agent.exe` compilé pour Windows/amd64 avec la cible
  `10.144.13.25:9090`.

Cette adresse peut changer si le DHCP du téléphone attribue une nouvelle IP.
Après reconnexion, vérifier l'adresse avec `ipconfig`, puis s'assurer que le
binaire, le certificat TLS et le listener utilisent toujours la même adresse.

Le code source a également été corrigé pour qu'un PC sans batterie puisse
s'enrôler. Le fichier `backend\agent.exe` déjà présent a été compilé avant cette
correction : reconstruire l'exécutable depuis le code source avant de distribuer
la version mise à jour.

## 10. Fichiers source principaux

- Agent et boucle d'envoi : `backend\cmd\agent\main.go`
- Collecte Windows : `backend\internal\battery\battery_windows.go`
- Collecte macOS (`pmset`) : `backend\internal\battery\battery_darwin.go`
- Collecte Linux (sysfs) : `backend\internal\battery\battery_linux.go`
- Adresse et CA embarqués : `backend\cmd\agent\embedded.go`,
  `backend\cmd\agent\server-ca.pem`
- Identité persistante : `backend\internal\agentstate\state.go`
- Client TCP/TLS : `backend\internal\agenttcp\client.go`
- Format et validation des messages : `backend\internal\agenttcp\protocol.go`
- Listener TLS : `backend\internal\agenttcp\server.go`
- Écritures PostgreSQL : `backend\internal\agenttcp\postgres.go`
- Endpoint batterie : `backend\internal\handlers\battery.go`
- Routes API protégées : `backend\internal\routes\routes.go`
- Inventaire frontend : `frontend\components\inventory\inventory-table.tsx`
