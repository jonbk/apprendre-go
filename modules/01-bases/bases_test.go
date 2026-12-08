package bases

import (
	"maps"
	"slices"
	"testing"
)

// Un test est une fonction TestXxx(t *testing.T) dans un fichier *_test.go.
// t.Errorf signale un échec et continue ; t.Fatalf signale un échec et s'arrête.

func TestSomme(t *testing.T) {
	if got := Somme([]int{1, 2, 3, 4}); got != 10 {
		t.Errorf("Somme([1 2 3 4]) = %d, attendu 10", got)
	}
	if got := Somme(nil); got != 0 {
		t.Errorf("Somme(nil) = %d, attendu 0", got)
	}
}

func TestFizzBuzz(t *testing.T) {
	attendu := []string{"1", "2", "Fizz", "4", "Buzz", "Fizz", "7", "8", "Fizz", "Buzz", "11", "Fizz", "13", "14", "FizzBuzz"}
	got := FizzBuzz(15)
	// On ne peut pas comparer deux slices avec == : slices.Equal le fait.
	if !slices.Equal(got, attendu) {
		t.Errorf("FizzBuzz(15) = %v\nattendu        %v", got, attendu)
	}
}

func TestMoyenne(t *testing.T) {
	m, ok := Moyenne([]float64{10, 15, 20})
	if !ok || m != 15 {
		t.Errorf("Moyenne([10 15 20]) = %v, %v ; attendu 15, true", m, ok)
	}
	if _, ok := Moyenne(nil); ok {
		t.Error("Moyenne(nil) doit renvoyer ok = false")
	}
}

func TestCompterMots(t *testing.T) {
	got := CompterMots("Le chat et le  CHIEN et le chat")
	attendu := map[string]int{"le": 3, "chat": 2, "et": 2, "chien": 1}
	if !maps.Equal(got, attendu) {
		t.Errorf("CompterMots = %v, attendu %v", got, attendu)
	}
}

func TestInverser(t *testing.T) {
	// Un « test en table » : la forme idiomatique en Go, vue en détail au module 06.
	cas := []struct{ entree, attendu string }{
		{"abc", "cba"},
		{"café", "éfac"},
		{"", ""},
		{"Go 🚀", "🚀 oG"},
	}
	for _, c := range cas {
		if got := Inverser(c.entree); got != c.attendu {
			t.Errorf("Inverser(%q) = %q, attendu %q", c.entree, got, c.attendu)
		}
	}
}

func TestInitiales(t *testing.T) {
	cas := map[string]string{
		"jean-luc picard": "JLP",
		"Ada Lovelace":    "AL",
		"émile  zola":     "ÉZ",
	}
	for entree, attendu := range cas {
		if got := Initiales(entree); got != attendu {
			t.Errorf("Initiales(%q) = %q, attendu %q", entree, got, attendu)
		}
	}
}
