// Paquet generiques : fonctions et types génériques, itérateurs.
package generiques

import (
	"cmp"
	"iter"
)

// Filtrer renvoie les éléments pour lesquels garder renvoie true (≈ array_filter).
func Filtrer[T any](s []T, garder func(T) bool) []T {
	var resultat []T
	for _, v := range s {
		if garder(v) {
			resultat = append(resultat, v)
		}
	}
	return resultat
}

// Transformer applique f à chaque élément (≈ array_map). Le type de sortie U peut
// différer du type d'entrée T.
func Transformer[T, U any](s []T, f func(T) U) []U {
	resultat := make([]U, 0, len(s))
	for _, v := range s {
		resultat = append(resultat, f(v))
	}
	return resultat
}

// Reduire combine les éléments un à un à partir d'une valeur initiale (≈ array_reduce).
func Reduire[T, A any](s []T, initial A, f func(A, T) A) A {
	acc := initial
	for _, v := range s {
		acc = f(acc, v)
	}
	return acc
}

// Max renvoie le plus grand élément, et false si le slice est vide.
// La contrainte cmp.Ordered autorise l'opérateur > : entiers, flottants, chaînes.
func Max[T cmp.Ordered](s []T) (T, bool) {
	// var zero T : la valeur zéro de T, quel que soit T. C'est la seule façon
	// d'écrire « rien » pour un type générique.
	var zero T
	if len(s) == 0 {
		return zero, false
	}
	m := s[0]
	for _, v := range s[1:] {
		if v > m {
			m = v
		}
	}
	return m, true
}

// GrouperPar range les éléments dans une map selon la clé que renvoie cle.
// K doit être comparable pour servir de clé de map.
func GrouperPar[T any, K comparable](s []T, cle func(T) K) map[K][]T {
	groupes := make(map[K][]T)
	for _, v := range s {
		k := cle(v)
		groupes[k] = append(groupes[k], v)
	}
	return groupes
}

// Pile est une pile LIFO générique. Sa valeur zéro est une pile vide, prête à
// l'emploi : on écrit var p Pile[int], sans constructeur.
type Pile[T any] struct {
	elements []T
}

// Empiler ajoute une valeur au sommet.
func (p *Pile[T]) Empiler(v T) {
	p.elements = append(p.elements, v)
}

// Depiler retire et renvoie le sommet, et false si la pile est vide.
func (p *Pile[T]) Depiler() (T, bool) {
	var zero T
	if len(p.elements) == 0 {
		return zero, false
	}
	dernier := len(p.elements) - 1
	v := p.elements[dernier]
	// On raccourcit le slice : le tableau sous-jacent reste, sa longueur diminue.
	p.elements = p.elements[:dernier]
	return v, true
}

// Taille renvoie le nombre d'éléments.
func (p *Pile[T]) Taille() int {
	return len(p.elements)
}

// Pairs produit les entiers pairs de 0 inclus à limite exclu, à la demande.
func Pairs(limite int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 0; i < limite; i += 2 {
			// Si la boucle appelante s'arrête (break), yield renvoie false et on doit
			// arrêter de produire : continuer provoquerait un panic.
			if !yield(i) {
				return
			}
		}
	}
}

// Fibonacci produit la suite infinie 0, 1, 1, 2, 3, 5… C'est la boucle appelante
// qui décide quand s'arrêter.
func Fibonacci() iter.Seq[int] {
	return func(yield func(int) bool) {
		a, b := 0, 1
		for {
			if !yield(a) {
				return
			}
			a, b = b, a+b
		}
	}
}

// Prendre renvoie un itérateur limité aux n premières valeurs de seq.
// C'est un itérateur qui en enveloppe un autre, comme un pipeline.
func Prendre[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}
		compte := 0
		for v := range seq {
			if !yield(v) {
				return
			}
			compte++
			if compte == n {
				return
			}
		}
	}
}
