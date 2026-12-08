// Paquet structs : structs, méthodes, valeurs et pointeurs.
package structs

import (
	"errors"
	"fmt"
	"slices"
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
	// &Compte{...} crée la struct et renvoie son adresse. Go la place sur le tas
	// automatiquement si elle survit à la fonction : pas de malloc ni de free.
	return &Compte{Titulaire: titulaire}
}

// Deposer ajoute un montant positif au solde. Le receveur est un pointeur (*Compte) :
// la modification touche le vrai compte.
func (c *Compte) Deposer(montant int64) {
	c.solde += montant
}

// Retirer retire un montant, ou renvoie ErrSoldeInsuffisant sans rien modifier.
func (c *Compte) Retirer(montant int64) error {
	if montant > c.solde {
		return ErrSoldeInsuffisant
	}
	c.solde -= montant
	return nil
}

// Solde renvoie le solde en centimes. Le receveur pointeur est là par cohérence :
// les autres méthodes en ont un.
func (c *Compte) Solde() int64 {
	return c.solde
}

// String rend le compte lisible, par exemple « Ada : 12,34 € ».
// Avoir une méthode String() string fait du type un fmt.Stringer, l'équivalent de
// __toString : fmt.Println et %v l'utilisent automatiquement.
func (c *Compte) String() string {
	return fmt.Sprintf("%s : %d,%02d €", c.Titulaire, c.solde/100, c.solde%100)
}

// Virer déplace un montant d'un compte à l'autre, ou ne fait rien si le solde de
// l'émetteur ne suffit pas.
func Virer(de, vers *Compte, montant int64) error {
	if err := de.Retirer(montant); err != nil {
		// %w « emballe » l'erreur d'origine : l'appelant peut encore la reconnaître
		// avec errors.Is (module 04).
		return fmt.Errorf("virement de %s vers %s : %w", de.Titulaire, vers.Titulaire, err)
	}
	vers.Deposer(montant)
	return nil
}

// DoublerCopie reçoit une copie de n : la doubler ne change rien chez l'appelant.
// Cette fonction est volontairement inutile, pour la démonstration.
func DoublerCopie(n int) {
	n *= 2
	_ = n // sans cette ligne, le compilateur refuse une variable écrite mais jamais lue
}

// DoublerPointeur reçoit l'adresse d'un entier et double la valeur pointée.
func DoublerPointeur(n *int) {
	// *n désigne l'entier pointé, et non le pointeur lui-même.
	*n *= 2
}

// SansDoublons renvoie un NOUVEAU slice sans doublons, dans l'ordre de première
// apparition. Le slice reçu ne doit pas être modifié.
func SansDoublons(valeurs []string) []string {
	// map[string]struct{} sert d'ensemble : struct{} n'occupe aucun octet.
	vus := make(map[string]struct{}, len(valeurs))
	resultat := make([]string, 0, len(valeurs))
	for _, v := range valeurs {
		if _, deja := vus[v]; deja {
			continue
		}
		vus[v] = struct{}{}
		resultat = append(resultat, v)
	}
	return resultat
}

// Trier renvoie une copie triée du slice, sans modifier l'original.
func Trier(valeurs []int) []int {
	// slices.Sort trie sur place. Sans Clone, on trierait le tableau de l'appelant :
	// c'est exactement le piège du partage de slice.
	copie := slices.Clone(valeurs)
	slices.Sort(copie)
	return copie
}
