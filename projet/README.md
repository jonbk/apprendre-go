# 08 · Projet : une API de prise de rendez-vous

Un petit salon prend des rendez-vous en ligne. L'API expose les prestations, prend les réservations, refuse
les créneaux déjà pris ou hors des horaires d'ouverture, et envoie un rappel avant chaque rendez-vous.

On l'écrit **sans framework**, avec la bibliothèque standard seulement, plus un driver SQLite. Tu y retrouves
tous les modules précédents, appliqués au web.

## L'architecture

```
projet/
├── cmd/rdv/main.go        l'assemblage : config, stockage, HTTP, rappels, arrêt propre
└── internal/              « internal » : importable seulement depuis ce module (vrai private de paquet)
    ├── rdv/               le métier : types, règles, erreurs. Ne connaît ni HTTP ni SQL.
    ├── stockage/          deux implémentations de rdv.Store : mémoire et SQLite
    ├── web/               handlers HTTP et middlewares
    ├── rappels/           la tâche de fond
    └── config/            les variables d'environnement
```

Les dépendances vont toutes **vers `rdv`** : le métier ne dépend de rien. C'est l'architecture hexagonale que tu
connais, sans les dossiers `Domain/`, `Infrastructure/` et `Application/` : en Go, on reste à plat.

## L'API

| Méthode | Chemin | Réponse |
|---|---|---|
| `GET` | `/sante` | `200 {"statut":"ok"}` |
| `GET` | `/prestations` | `200` liste des prestations |
| `GET` | `/rendez-vous?jour=2030-01-07` | `200` rendez-vous du jour (aujourd'hui par défaut), `400` si la date est invalide |
| `POST` | `/rendez-vous` | `201` + `Location`, `400` JSON invalide, `422` validation, `404` prestation inconnue, `409` créneau pris, `401` sans jeton |
| `DELETE` | `/rendez-vous/{id}` | `204`, `404`, `400` id invalide, `401` sans jeton |

Toute erreur renvoie `{"erreur": "…"}`, avec en plus `"champ"` pour une `422`.

## Les étapes

Chaque étape a ses tests, préfixés `TestEtapeN_`. Les fichiers contiennent déjà les types, les signatures et
la documentation : il te reste à écrire le corps des fonctions marquées `à faire : étape N`.

```bash
./dev go test ./projet/... -run Etape1   # tests de l'étape 1 seulement
./dev go test -race ./projet/...         # tout le projet, avec le détecteur de courses
```

### Étape 1 · Serveur HTTP, routes, JSON (1 h)

Fichier : `internal/web/serveur.go` (`NouveauServeur`, `sante`, `listerPrestations`, `ecrireJSON`).

- `http.NewServeMux()` et les motifs `"GET /prestations"` (méthode + chemin, Go 1.22+).
- Un handler : `func(w http.ResponseWriter, r *http.Request)`. On **écrit** la réponse, on ne la renvoie pas.
- `encoding/json` et les étiquettes de struct (`json:"duree_minutes"`).
- Ordre d'écriture : en-têtes, puis `WriteHeader`, puis corps.
- Tests sans réseau avec `httptest.NewRecorder`.

Une fois les tests verts, lance-le pour de vrai : `RDV_JETON=x RDV_BASE=memoire ./dev go run ./projet/cmd/rdv`
(`compose.yaml` transmet les variables `RDV_*` et publie le port 8080), puis `curl localhost:8080/prestations`.

### Étape 2 · Métier, validation, erreurs HTTP (1 h 30)

Fichiers : `internal/rdv/` (`Chevauche`, `Reserver`, `RendezVousDuJour`, `Annuler`),
`internal/stockage/memoire.go` (le reste du stockage), `internal/web/serveur.go` (création, liste, annulation,
`ecrireErreur`).

- Le métier renvoie des erreurs métier (`ErrConflit`, `*ErrValidation`). **Un seul endroit**,
  `ecrireErreur`, les traduit en codes HTTP.
- `json.Decoder` + `DisallowUnknownFields`, `http.MaxBytesReader`.
- `r.PathValue("id")`, `r.URL.Query().Get("jour")`.
- Le `sync.Mutex` de `Service` : pourquoi `TestEtape2_ReserverEnParallele` échoue-t-il sans lui ?
- Le paquet de test externe `rdv_test`.

### Étape 3 · Middlewares (1 h)

Fichier : `internal/web/middleware.go`.

- Un middleware est une fonction `func(http.Handler) http.Handler`, sans interface ni conteneur.
- Retenir le code de statut en enveloppant le `ResponseWriter` (embedding, module 03).
- `recover` dans un `defer` (module 04).
- `crypto/subtle.ConstantTimeCompare` : pourquoi pas `==` pour un jeton ?
- `log/slog` : des logs structurés.

### Étape 4 · SQLite (1 h 30)

Fichier : `internal/stockage/sqlite.go`. Le test de contrat (`contrat_test.go`) exécute **les mêmes tests**
sur la mémoire et sur SQLite.

- `database/sql` : un pool de connexions, pas une connexion. `QueryContext`, `QueryRowContext`, `ExecContext`.
- `rows.Close()` dans un `defer`, `rows.Err()` à la fin de la boucle.
- `sql.ErrNoRows` traduite en `rdv.ErrIntrouvable`.
- Paramètres `?` : jamais de concaténation dans du SQL.
- `//go:embed schema.sql` : le schéma intégré au binaire.
- L'import « blanc » du driver : `_ "modernc.org/sqlite"`.

### Étape 5 · Tâche de fond et arrêt propre (1 h)

Fichiers : `internal/rappels/rappels.go`, puis lis `cmd/rdv/main.go`.

- `time.Ticker` + `select` sur `ctx.Done()`.
- Les tests avec `testing/synctest` : une heure simulée en quelques microsecondes.
- Dans `main.go` : `signal.NotifyContext`, `http.Server.Shutdown`, les timeouts du serveur. Envoie un Ctrl+C
  pendant une requête et observe l'arrêt.

### Étape 6 · Configuration et production (45 min)

Fichiers : `internal/config/config.go`, `Dockerfile`.

- `getenv` injecté pour tester sans toucher à l'environnement.
- `errors.Join` pour signaler toutes les erreurs de configuration d'un coup.
- Build multi-étapes, `CGO_ENABLED=0`, image distroless `nonroot` d'environ 20 Mo.

```bash
docker build -t rdv -f projet/Dockerfile .
docker run --rm -p 8080:8080 -e RDV_JETON=s3cret -v rdv-data:/data rdv
```

## Pour aller plus loin

- Une route `GET /rendez-vous/{id}`, puis `PATCH` pour déplacer un rendez-vous.
- Les créneaux libres d'une journée : `GET /creneaux?jour=…&prestation=…`.
- Un vrai envoi de rappel par webhook avec `net/http` en client, `context.WithTimeout` et des tentatives.
- Exposer des métriques Prometheus (`prometheus/client_golang`).
- Profiler avec `net/http/pprof` et `go tool pprof`.
