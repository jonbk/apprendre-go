// Paquet generiques : fonctions et types génériques, itérateurs.
package generiques

import (
	"cmp"
	"iter"
)

// Filtrer renvoie les éléments pour lesquels garder renvoie true (≈ array_filter).
func Filtrer[T any](s []T, garder func(T) bool) []T {
	panic("à faire")
}

// Transformer applique f à chaque élément (≈ array_map). Le type de sortie U peut
// différer du type d'entrée T.
func Transformer[T, U any](s []T, f func(T) U) []U {
	panic("à faire")
}

// Reduire combine les éléments un à un à partir d'une valeur initiale (≈ array_reduce).
func Reduire[T, A any](s []T, initial A, f func(A, T) A) A {
	panic("à faire")
}

// Max renvoie le plus grand élément, et false si le slice est vide.
// La contrainte cmp.Ordered autorise l'opérateur > : entiers, flottants, chaînes.
func Max[T cmp.Ordered](s []T) (T, bool) {
	panic("à faire")
}

// GrouperPar range les éléments dans une map selon la clé que renvoie cle.
// K doit être comparable pour servir de clé de map.
func GrouperPar[T any, K comparable](s []T, cle func(T) K) map[K][]T {
	panic("à faire")
}

// Pile est une pile LIFO générique. Sa valeur zéro est une pile vide, prête à
// l'emploi : on écrit var p Pile[int], sans constructeur.
type Pile[T any] struct {
	elements []T
}

// Empiler ajoute une valeur au sommet.
func (p *Pile[T]) Empiler(v T) {
	panic("à faire")
}

// Depiler retire et renvoie le sommet, et false si la pile est vide.
func (p *Pile[T]) Depiler() (T, bool) {
	panic("à faire")
}

// Taille renvoie le nombre d'éléments.
func (p *Pile[T]) Taille() int {
	panic("à faire")
}

// Pairs produit les entiers pairs de 0 inclus à limite exclu, à la demande.
func Pairs(limite int) iter.Seq[int] {
	panic("à faire")
}

// Fibonacci produit la suite infinie 0, 1, 1, 2, 3, 5… C'est la boucle appelante
// qui décide quand s'arrêter.
func Fibonacci() iter.Seq[int] {
	panic("à faire")
}

// Prendre renvoie un itérateur limité aux n premières valeurs de seq.
// C'est un itérateur qui en enveloppe un autre, comme un pipeline.
func Prendre[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	panic("à faire")
}
