package structs

import (
	"errors"
	"slices"
	"testing"
)

func TestCompte(t *testing.T) {
	c := NouveauCompte("Ada")
	c.Deposer(1500)
	if err := c.Retirer(500); err != nil {
		t.Fatalf("Retirer(500) : erreur inattendue %v", err)
	}
	if c.Solde() != 1000 {
		t.Errorf("solde = %d, attendu 1000", c.Solde())
	}
	if err := c.Retirer(5000); !errors.Is(err, ErrSoldeInsuffisant) {
		t.Errorf("Retirer(5000) = %v, attendu ErrSoldeInsuffisant", err)
	}
	if c.Solde() != 1000 {
		t.Errorf("un retrait refusé ne doit pas toucher au solde : %d", c.Solde())
	}
}

func TestCompteString(t *testing.T) {
	c := NouveauCompte("Ada")
	c.Deposer(1234)
	if got := c.String(); got != "Ada : 12,34 €" {
		t.Errorf("String() = %q", got)
	}
	c.Retirer(1230)
	if got := c.String(); got != "Ada : 0,04 €" {
		t.Errorf("String() = %q", got)
	}
}

func TestVirer(t *testing.T) {
	a, b := NouveauCompte("Ada"), NouveauCompte("Bob")
	a.Deposer(1000)
	if err := Virer(a, b, 300); err != nil {
		t.Fatal(err)
	}
	if a.Solde() != 700 || b.Solde() != 300 {
		t.Errorf("soldes = %d et %d, attendu 700 et 300", a.Solde(), b.Solde())
	}
	err := Virer(b, a, 1000)
	if !errors.Is(err, ErrSoldeInsuffisant) {
		t.Errorf("erreur = %v, attendu ErrSoldeInsuffisant (emballée)", err)
	}
	if err != nil && err.Error() != "virement de Bob vers Ada : solde insuffisant" {
		t.Errorf("message = %q", err.Error())
	}
}

func TestPointeurs(t *testing.T) {
	n := 21
	DoublerCopie(n)
	if n != 21 {
		t.Errorf("DoublerCopie ne doit pas modifier n : %d", n)
	}
	DoublerPointeur(&n)
	if n != 42 {
		t.Errorf("DoublerPointeur(&n) : n = %d, attendu 42", n)
	}
}

func TestPartageDeSlice(t *testing.T) {
	// Démonstration : ce test passe tout seul, lis-le.
	original := []int{1, 2, 3}
	alias := original
	alias[0] = 99
	if original[0] != 99 {
		t.Error("les deux slices partagent le même tableau : original[0] devrait valoir 99")
	}
}

func TestSansDoublons(t *testing.T) {
	entree := []string{"b", "a", "b", "c", "a"}
	got := SansDoublons(entree)
	if !slices.Equal(got, []string{"b", "a", "c"}) {
		t.Errorf("SansDoublons = %v", got)
	}
	if !slices.Equal(entree, []string{"b", "a", "b", "c", "a"}) {
		t.Errorf("l'entrée a été modifiée : %v", entree)
	}
}

func TestTrier(t *testing.T) {
	entree := []int{3, 1, 2}
	got := Trier(entree)
	if !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("Trier = %v", got)
	}
	if !slices.Equal(entree, []int{3, 1, 2}) {
		t.Errorf("l'entrée a été modifiée : %v", entree)
	}
}
