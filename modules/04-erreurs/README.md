# 04 · Erreurs (1 h)

Go n'a pas d'exceptions. Une erreur est une **valeur** ordinaire, renvoyée en dernier résultat :

```go
u, err := Trouver(42)
if err != nil {
    return fmt.Errorf("chargement du profil : %w", err)   // on ajoute du contexte et on remonte
}
```

Oui, on écrit `if err != nil` partout. C'est voulu : chaque chemin d'erreur est visible dans le code, au lieu
d'une exception qui traverse dix couches sans qu'on la voie.

## Les trois formes d'erreur

| Forme | Exemple | Pour l'appelant |
|---|---|---|
| Sentinelle | `var ErrIntrouvable = errors.New("introuvable")` | `errors.Is(err, ErrIntrouvable)` |
| Type d'erreur | `type ErrValidation struct{ Champ string }` + `Error()` | `errors.As(err, &cible)` pour lire les champs |
| Opaque | `fmt.Errorf("lecture impossible")` | seulement `err != nil` |

- `%w` dans `fmt.Errorf` **emballe** l'erreur : `errors.Is` et `errors.As` la retrouvent à travers les couches,
  comme le `previous` d'une exception PHP.
- `%v` affiche l'erreur sans l'emballer : la chaîne est cassée, c'est volontaire quand on veut cacher le détail.
- `errors.Join(e1, e2)` regroupe plusieurs erreurs (validation de formulaire, par exemple).

## `defer`, `panic`, `recover`

- `defer f()` exécute `f` à la sortie de la fonction, quoi qu'il arrive. C'est le `finally` de Go, et on
  l'utilise pour fermer un fichier ou libérer un verrou.
- `panic` arrête l'exécution normale. Il est réservé aux **bugs** (indice hors limites, état impossible),
  jamais aux cas métier.
- `recover()`, appelé dans un `defer`, rattrape un `panic`. On s'en sert à la frontière d'un système : un
  serveur HTTP ne doit pas tomber à cause d'une seule requête (projet, étape 3).

## Exercice

Complète `erreurs.go` : `./dev go test ./modules/04-erreurs/`.
