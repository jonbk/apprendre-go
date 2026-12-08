# Apprendre Go quand on vient de PHP

Une formation courte et pratique pour un développeur PHP expérimenté. On passe très vite sur ce qui ressemble à
PHP et on s'attarde sur ce qui change vraiment : les types, les pointeurs, les interfaces implicites, les erreurs
sans exceptions, la concurrence. Puis on construit une vraie API web, et on termine en la refaisant avec
Laravel Go.

## Le principe : des tests à faire passer

Chaque exercice est livré avec ses tests, et ils échouent au départ. Ton travail est de les faire passer.

```bash
./dev go test ./modules/01-bases/            # lance les tests d'un module
./dev go test ./modules/01-bases/ -run Fizz  # un seul test (le nom est une regexp)
./dev go test ./modules/01-bases/ -v         # avec le détail de chaque test
```

Une fonction pas encore écrite contient `panic("à faire")` : le test s'arrête dessus et te montre la
prochaine à écrire. Quand tout est vert, tu passes au module suivant. Les corrections sont sur la branche `solutions` :
regarde-les **après** avoir trouvé, pour comparer ta version à une écriture idiomatique.

```bash
git diff main solutions -- modules/01-bases/
```

## Installation : Docker seulement

Rien à installer à part Docker. Go 1.27 tourne dans un conteneur (`compose.yaml`), et le script `./dev`
y lance n'importe quelle commande, depuis le dossier où tu te trouves :

```bash
./dev go version                 # première fois : télécharge l'image golang:1.27
./dev go test ./modules/01-bases/
./dev                            # un shell dans le conteneur, pour enchaîner les commandes
```

Les dépendances et le cache de compilation restent dans des volumes Docker : seul le premier lancement est lent.
Dans ce parcours, toute commande `go …` s'écrit `./dev go …` (ou se tape directement dans le shell de `./dev`).

**Éditeur.** Pour l'autocomplétion et la navigation, l'éditeur a besoin de Go : ouvre le dépôt dans le
conteneur décrit par `.devcontainer/` (VS Code : « Dev Containers: Reopen in Container » ; GoLand : *Remote
Development → Dev Containers*). Tout reste dans Docker.

## Le parcours

Compte une séance de 1 h à 1 h 30 par ligne. Les modules 00 à 02 vont vite si tu enchaînes.

| # | Module | Ce que tu apprends | Équivalent PHP le plus proche |
|---|---|---|---|
| 00 | [Outillage](modules/00-outillage/) | `go run`, `go build`, modules, `gofmt`, `go vet` | Composer, PHP-CS-Fixer, PHPStan |
| 01 | [Bases éclair](modules/01-bases/) | types, `:=`, la seule boucle `for`, slices, maps, chaînes et runes | tout ce que tu sais déjà, en typé |
| 02 | [Structs et pointeurs](modules/02-structs/) | structs, méthodes, valeur ou pointeur, pièges des slices | classes sans héritage, objets par référence |
| 03 | [Interfaces](modules/03-interfaces/) | interfaces implicites, composition par embedding, `switch` sur le type | `implements`, traits, `instanceof` |
| 04 | [Erreurs](modules/04-erreurs/) | l'erreur est une valeur, `%w`, `errors.Is` / `errors.As`, `panic` | exceptions, `try/catch` |
| 05 | [Génériques et itérateurs](modules/05-generiques/) | fonctions et types génériques, contraintes, `iter.Seq` | les génériques de PHPStan, les générateurs (`yield`) |
| 06 | [Tests](modules/06-tests/) | tests en table, sous-tests, benchmarks, fuzzing, exemples | PHPUnit et ses data providers |
| 07 | [Concurrence](modules/07-concurrence/) | goroutines, channels, `select`, `sync`, `context` | rien de natif : Swoole, ReactPHP, Messenger |
| 08 | [Projet web : étapes 1 à 6](projet/) | API de prise de rendez-vous, de `net/http` jusqu'à Docker | Symfony / Laravel, mais à la main |
| 09 | [Laravel Go](laravel-go/) | refaire le projet avec le framework, et comparer | Laravel PHP |

Le module 09 n'arrive qu'à la fin, exprès : un framework cache ce que tu es venu apprendre. Une fois le projet
écrit à la main, tu verras exactement ce que Laravel Go t'apporte.

## Le projet fil rouge

`projet/` est une petite API de prise de rendez-vous (prestations, créneaux, conflits, rappels). Tu la construis
en six étapes, chacune avec ses tests :

1. serveur HTTP, routes, JSON ;
2. métier et validation, codes HTTP, gestion des erreurs ;
3. middlewares : logs, récupération des `panic`, authentification ;
4. persistance SQLite, avec la même interface que le stockage en mémoire ;
5. tâche de fond (rappels), arrêt propre du serveur ;
6. configuration, logs structurés, image Docker.

## Antisèche

[PHP-VERS-GO.md](PHP-VERS-GO.md) : la correspondance PHP vers Go, à garder ouverte à côté.

## Pour aller plus loin

- [A Tour of Go](https://go.dev/tour/) : le tour officiel, interactif.
- [Effective Go](https://go.dev/doc/effective_go) : le style idiomatique.
- [Go by Example](https://gobyexample.com/) : un exemple court par notion.
- La bibliothèque standard : lire le code de `net/http` est une très bonne école.
