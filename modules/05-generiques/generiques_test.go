package generiques

import (
	"slices"
	"strings"
	"testing"
)

func TestFiltrer(t *testing.T) {
	got := Filtrer([]int{1, 2, 3, 4, 5, 6}, func(n int) bool { return n%2 == 0 })
	if !slices.Equal(got, []int{2, 4, 6}) {
		t.Errorf("Filtrer = %v", got)
	}
	mots := Filtrer([]string{"go", "php", "rust"}, func(s string) bool { return len(s) > 2 })
	if !slices.Equal(mots, []string{"php", "rust"}) {
		t.Errorf("Filtrer sur des chaînes = %v", mots)
	}
}

func TestTransformer(t *testing.T) {
	got := Transformer([]string{"go", "php"}, func(s string) int { return len(s) })
	if !slices.Equal(got, []int{2, 3}) {
		t.Errorf("Transformer = %v", got)
	}
}

func TestReduire(t *testing.T) {
	somme := Reduire([]int{1, 2, 3}, 0, func(acc, n int) int { return acc + n })
	if somme != 6 {
		t.Errorf("somme = %d", somme)
	}
	phrase := Reduire([]string{"a", "b"}, ">", func(acc, s string) string { return acc + s })
	if phrase != ">ab" {
		t.Errorf("phrase = %q", phrase)
	}
}

func TestMax(t *testing.T) {
	if m, ok := Max([]int{3, 9, 2}); !ok || m != 9 {
		t.Errorf("Max(ints) = %v, %v", m, ok)
	}
	if m, ok := Max([]string{"poire", "abricot", "pomme"}); !ok || m != "pomme" {
		t.Errorf("Max(strings) = %v, %v", m, ok)
	}
	if _, ok := Max([]float64{}); ok {
		t.Error("Max(vide) doit renvoyer ok = false")
	}
}

func TestGrouperPar(t *testing.T) {
	g := GrouperPar([]string{"ada", "bob", "alan", "bea"}, func(s string) string { return s[:1] })
	if !slices.Equal(g["a"], []string{"ada", "alan"}) || !slices.Equal(g["b"], []string{"bob", "bea"}) {
		t.Errorf("GrouperPar = %v", g)
	}
}

func TestPile(t *testing.T) {
	var p Pile[string] // la valeur zéro est utilisable telle quelle
	p.Empiler("a")
	p.Empiler("b")
	if p.Taille() != 2 {
		t.Errorf("Taille = %d", p.Taille())
	}
	if v, ok := p.Depiler(); !ok || v != "b" {
		t.Errorf("Depiler = %q, %v ; attendu b", v, ok)
	}
	if v, ok := p.Depiler(); !ok || v != "a" {
		t.Errorf("Depiler = %q, %v ; attendu a", v, ok)
	}
	if _, ok := p.Depiler(); ok {
		t.Error("Depiler sur une pile vide doit renvoyer ok = false")
	}
}

func TestPairs(t *testing.T) {
	// slices.Collect consomme un itérateur et en fait un slice.
	if got := slices.Collect(Pairs(9)); !slices.Equal(got, []int{0, 2, 4, 6, 8}) {
		t.Errorf("Pairs(9) = %v", got)
	}
	// Un break doit arrêter la production proprement (sinon : panic).
	var vus []int
	for n := range Pairs(100) {
		if n > 4 {
			break
		}
		vus = append(vus, n)
	}
	if !slices.Equal(vus, []int{0, 2, 4}) {
		t.Errorf("avec break : %v", vus)
	}
}

func TestFibonacciPrendre(t *testing.T) {
	got := slices.Collect(Prendre(Fibonacci(), 10))
	if !slices.Equal(got, []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34}) {
		t.Errorf("10 premiers Fibonacci = %v", got)
	}
	if got := slices.Collect(Prendre(Fibonacci(), 0)); len(got) != 0 {
		t.Errorf("Prendre(…, 0) = %v", got)
	}
	// Prendre fonctionne avec n'importe quel itérateur, de n'importe quel type.
	mots := slices.Collect(Prendre(slices.Values([]string{"a", "b", "c"}), 2))
	if strings.Join(mots, "") != "ab" {
		t.Errorf("Prendre sur des chaînes = %v", mots)
	}
}
