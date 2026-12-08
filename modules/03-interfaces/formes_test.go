package interfaces

import (
	"fmt"
	"math"
	"testing"
	"time"
)

func TestAireTotale(t *testing.T) {
	formes := []Forme{Rectangle{2, 3}, Cercle{1}}
	attendu := 6 + math.Pi
	// On ne compare jamais deux float avec == : on tolère une petite marge.
	if got := AireTotale(formes); math.Abs(got-attendu) > 1e-9 {
		t.Errorf("AireTotale = %v, attendu %v", got, attendu)
	}
}

func TestNoms(t *testing.T) {
	// Dans une condition de if, un littéral comme Rectangle{} doit être entre
	// parenthèses : sinon l'accolade serait lue comme le début du bloc.
	if (Rectangle{}).Nom() != "rectangle" || (Cercle{}).Nom() != "cercle" {
		t.Error("Nom() doit renvoyer « rectangle » et « cercle »")
	}
}

func TestStringer(t *testing.T) {
	// fmt.Sprint appelle String() tout seul, car Rectangle est un fmt.Stringer.
	if got := fmt.Sprint(Rectangle{2, 3.5}); got != "rectangle 2x3.5" {
		t.Errorf("fmt.Sprint(Rectangle{2, 3.5}) = %q", got)
	}
}

func TestPlusGrande(t *testing.T) {
	f, ok := PlusGrande([]Forme{Rectangle{1, 1}, Cercle{2}, Rectangle{3, 3}})
	if !ok {
		t.Fatal("ok = false sur une liste non vide")
	}
	// L'assertion de type récupère le type concret derrière l'interface.
	c, estUnCercle := f.(Cercle)
	if !estUnCercle || c.Rayon != 2 {
		t.Errorf("PlusGrande = %v, attendu Cercle{2}", f)
	}
	if _, ok := PlusGrande(nil); ok {
		t.Error("PlusGrande(nil) doit renvoyer ok = false")
	}
}

func TestDecrire(t *testing.T) {
	cas := []struct {
		entree  any
		attendu string
	}{
		{42, "entier 42"},
		{"abc", `texte "abc"`},
		{Cercle{1}, "forme cercle"},
		{nil, "rien"},
		{3.14, "inconnu"},
	}
	for _, c := range cas {
		if got := Decrire(c.entree); got != c.attendu {
			t.Errorf("Decrire(%v) = %q, attendu %q", c.entree, got, c.attendu)
		}
	}
}

func TestEmbedding(t *testing.T) {
	creation := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	n := NouvelleNote("acheter du café", creation)
	// CreeLe et Depuis viennent d'Horodatage, et sont accessibles directement sur la note.
	if !n.CreeLe.Equal(creation) {
		t.Errorf("CreeLe = %v", n.CreeLe)
	}
	if got := n.Depuis(creation.Add(90 * time.Minute)); got != 90*time.Minute {
		t.Errorf("Depuis = %v, attendu 1h30m0s", got)
	}
	if n.Texte != "acheter du café" {
		t.Errorf("Texte = %q", n.Texte)
	}
}
