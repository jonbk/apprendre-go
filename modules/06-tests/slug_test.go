package slug

import (
	"fmt"
	"strings"
	"testing"
)

func TestSlugifier(t *testing.T) {
	cas := []struct {
		nom, entree, attendu string
	}{
		{"simple", "Bonjour le monde", "bonjour-le-monde"},
		{"accents", "Été 2026 : les Nouveautés !", "ete-2026-les-nouveautes"},
		{"ponctuation en bordure", "  --Go!--  ", "go"},
		{"séparateurs multiples", "a___b   c", "a-b-c"},
		{"vide", "", ""},
		{"rien d'utilisable", "?!  …", ""},
		{"cédille et majuscules", "FRANÇAIS Ça", "francais-ca"},
	}
	for _, c := range cas {
		// t.Run crée un sous-test nommé : go test -run 'TestSlugifier/accents'.
		t.Run(c.nom, func(t *testing.T) {
			// Les sous-tests sont indépendants : on peut les lancer en parallèle.
			t.Parallel()
			if got := Slugifier(c.entree); got != c.attendu {
				t.Errorf("Slugifier(%q) = %q, attendu %q", c.entree, got, c.attendu)
			}
		})
	}
}

// verifierSlug est une fonction utilitaire de test. t.Helper() fait pointer les
// messages d'échec sur la ligne de l'appelant, pas sur celle-ci.
func verifierSlug(t *testing.T, s string) {
	t.Helper()
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
			t.Errorf("caractère interdit %q dans %q", r, s)
		}
	}
	if strings.HasPrefix(s, "-") || strings.HasSuffix(s, "-") || strings.Contains(s, "--") {
		t.Errorf("tirets mal placés dans %q", s)
	}
}

// Le fuzzer part des cas fournis par f.Add, puis génère des variantes au hasard
// à la recherche d'une entrée qui casse une propriété.
func FuzzSlugifier(f *testing.F) {
	for _, graine := range []string{"Été 2026", "--a--", "œuvre", "\x00\xff", "日本語"} {
		f.Add(graine)
	}
	f.Fuzz(func(t *testing.T, entree string) {
		s := Slugifier(entree)
		verifierSlug(t, s)
		// Propriété d'idempotence : slugifier un slug ne change rien.
		if again := Slugifier(s); again != s {
			t.Errorf("non idempotent : %q → %q → %q", entree, s, again)
		}
	})
}

// Depuis Go 1.24, b.Loop() remplace la boucle classique for i := 0; i < b.N; i++.
func BenchmarkSlugifier(b *testing.B) {
	titre := "Été 2026 : les Nouveautés du salon, épisode 42 !"
	for b.Loop() {
		Slugifier(titre)
	}
}

// Un exemple est compilé et exécuté par go test : la sortie doit correspondre au
// commentaire Output. C'est une documentation qui ne peut pas mentir.
func ExampleSlugifier() {
	fmt.Println(Slugifier("Été 2026 : les Nouveautés !"))
	// Output: ete-2026-les-nouveautes
}
