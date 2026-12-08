# 02 · Structs et pointeurs (1 h)

C'est le premier vrai changement de mentalité. En PHP, un objet passé à une fonction est le **même** objet. En
Go, **tout est copié** : un entier, une struct, et même l'en-tête d'un slice.

## Structs et méthodes

```go
type Compte struct {
    Titulaire string // majuscule : visible hors du paquet (public)
    solde     int64  // minuscule : visible seulement dans le paquet (≈ private)
}

// Receveur pointeur : la méthode peut modifier le compte.
func (c *Compte) Deposer(montant int64) { c.solde += montant }

// Receveur valeur : la méthode travaille sur une copie et ne peut rien modifier.
func (c Compte) Solde() int64 { return c.solde }
```

- Pas de constructeur : par convention, on écrit une fonction `NouveauCompte(...) *Compte`.
- **Règle pratique** : si une méthode a besoin d'un receveur pointeur, mets-en un à toutes, pour que le type
  reste cohérent.
- `&x` prend l'adresse de `x`, et `*p` lit la valeur pointée. Go déréférence tout seul pour l'accès aux
  champs : `p.Titulaire` fonctionne directement, sans `(*p).Titulaire`.
- Il n'y a pas d'arithmétique de pointeurs : c'est bien plus sûr qu'en C.

## Le piège des slices

Un slice est une petite struct (pointeur vers un tableau, longueur, capacité). Le copier copie cette struct,
mais **pas le tableau** : deux slices peuvent donc partager les mêmes données.

```go
a := []int{1, 2, 3}
b := a        // b voit le même tableau que a
b[0] = 99     // a[0] vaut aussi 99 !
c := slices.Clone(a)  // une vraie copie
```

## Exercice

Complète `structs.go` : `./dev go test ./modules/02-structs/`.

## Pour vérifier que tu as compris

- Pourquoi `DoublerCopie` ne modifie-t-elle pas la variable de l'appelant ?
- Dans `TestPartageDeSlice`, pourquoi l'original est-il modifié alors qu'on a « copié » le slice ?
