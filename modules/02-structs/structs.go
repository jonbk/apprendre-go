// Paquet structs : structs, méthodes, valeurs et pointeurs.
package structs

import (
	"errors"
)

// Compte est un compte bancaire. Le solde est en centimes : jamais de float pour de l'argent.
type Compte struct {
	Titulaire string
	// solde commence par une minuscule : il est inaccessible hors du paquet.
	// On force ainsi le passage par Deposer et Retirer, comme un attribut private.
	solde int64
}

// ErrSoldeInsuffisant est une erreur « sentinelle » : une valeur fixe que l'appelant
// peut comparer. On approfondit au module 04.
var ErrSoldeInsuffisant = errors.New("solde insuffisant")

// NouveauCompte joue le rôle du constructeur. Il renvoie un pointeur : l'appelant
// manipule ainsi le compte lui-même, et non une copie.
func NouveauCompte(titulaire string) *Compte {
	panic("à faire")
}

// Deposer ajoute un montant positif au solde. Le receveur est un pointeur (*Compte) :
// la modification touche le vrai compte.
func (c *Compte) Deposer(montant int64) {
	panic("à faire")
}

// Retirer retire un montant, ou renvoie ErrSoldeInsuffisant sans rien modifier.
func (c *Compte) Retirer(montant int64) error {
	panic("à faire")
}

// Solde renvoie le solde en centimes. Le receveur pointeur est là par cohérence :
// les autres méthodes en ont un.
func (c *Compte) Solde() int64 {
	panic("à faire")
}

// String rend le compte lisible, par exemple « Ada : 12,34 € ».
// Avoir une méthode String() string fait du type un fmt.Stringer, l'équivalent de
// __toString : fmt.Println et %v l'utilisent automatiquement.
func (c *Compte) String() string {
	panic("à faire")
}

// Virer déplace un montant d'un compte à l'autre, ou ne fait rien si le solde de
// l'émetteur ne suffit pas.
func Virer(de, vers *Compte, montant int64) error {
	panic("à faire")
}

// DoublerCopie reçoit une copie de n : la doubler ne change rien chez l'appelant.
// Cette fonction est volontairement inutile, pour la démonstration.
func DoublerCopie(n int) {
	n *= 2
	_ = n // sans cette ligne, le compilateur refuse une variable écrite mais jamais lue
}

// DoublerPointeur reçoit l'adresse d'un entier et double la valeur pointée.
func DoublerPointeur(n *int) {
	panic("à faire")
}

// SansDoublons renvoie un NOUVEAU slice sans doublons, dans l'ordre de première
// apparition. Le slice reçu ne doit pas être modifié.
func SansDoublons(valeurs []string) []string {
	panic("à faire")
}

// Trier renvoie une copie triée du slice, sans modifier l'original.
func Trier(valeurs []int) []int {
	panic("à faire")
}
