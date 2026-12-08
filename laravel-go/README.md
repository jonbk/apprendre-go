# 09 · Refaire le projet avec Laravel Go

Tu as écrit l'API à la main. Refais-la maintenant avec [Laravel Go](https://laravel.com/go/docs), pour voir
exactement ce qu'un framework t'apporte, et ce qu'il te cache.

> Laravel Go est en **bêta (0.x)** au moment où ce module est écrit (décembre 2026) : des changements
> cassants restent possibles avant la 1.0. Vérifie chaque commande dans la doc officielle.

## Démarrer

```bash
curl -fsSL https://laravel.com/install.sh | sh   # l'outil `laravel` (lis le script avant de le lancer)
laravel new rdv-laravel --go
cd rdv-laravel
laravel dev                                      # app, worker de queue et Vite sur http://127.0.0.1:8000
```

Pour SQLite : importe `go.laravel.com/db/sqlite`, ajoute `sqlite.Driver` aux `Drivers` de `bootstrap/app.go`,
puis `DATABASE_URL=sqlite:storage/database.sqlite` dans `.env`.

## La correspondance

| Projet à la main | Laravel Go |
|---|---|
| `http.NewServeMux()` + `mux.HandleFunc("GET /prestations", …)` | `routes/api.go` : `route.Get("/prestations", prestations.Index)` (préfixe `/api`) |
| `func(w http.ResponseWriter, r *http.Request)` | `func(r *web.Request) *web.Response` : cette fois, on **renvoie** la réponse |
| `ecrireJSON(w, 200, v)` | `return web.JSON(v)` |
| `r.PathValue("id")` + `strconv.ParseInt` | `r.PathInt("id")` (404 automatique si ce n'est pas un entier) |
| `json.Decoder` + validation dans le service | `r.Validate[DemandeReservation]()` + une méthode `Rules()`, 422 automatique |
| `schema.sql` + `//go:embed` | `database/migrations/` + `laravel migrate` |
| `database/sql`, `Scan` colonne par colonne | `model.Query[models.RendezVous]().WhereEq(…).Get(r)`, `model.Create` |
| `rappels.Rappeleur` + `time.Ticker` | `commands/schedule.go` : `s.Call("rappels", …).Cron("*/5 * * * *")`, et `laravel schedule:work` |
| tests `httptest` | `tests.New(t)` : `client.PostJSON(…).AssertStatus(422)` |
| middlewares `func(http.Handler) http.Handler` | les middlewares du framework, l'auth intégrée |

## Exercice

1. Recrée les prestations et les rendez-vous : migrations, modèles, routes en lecture.
2. Porte `Reserver`. Où mettre la règle de chevauchement : un service, le modèle, la validation ? Compare avec
   ton paquet `rdv`.
3. Porte les tests de l'étape 2 avec `tests.New(t)`.
4. Remplace le `Rappeleur` par une tâche planifiée.
5. **Fais le bilan** :
   - combien de lignes dans chaque version ?
   - qu'as-tu gagné (validation, migrations, auth, tests) ?
   - qu'est-ce qui est devenu « magique », et saurais-tu le déboguer ?
   - lequel des deux choisirais-tu pour un vrai service, et pour quelle taille d'équipe ?

Il n'y a pas de bonne réponse : en Go, beaucoup d'équipes préfèrent la bibliothèque standard, et Laravel Go
parie sur l'inverse. Maintenant que tu as fait les deux, ton avis aura du poids.
