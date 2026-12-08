package slug

import "testing"

func TestSlugifier(t *testing.T) {
	cas := []struct {
		entree, attendu string
	}{
		{"Bonjour le monde", "bonjour-le-monde"},
		{"Été 2026 : les Nouveautés !", "ete-2026-les-nouveautes"},
		{"  --Go!--  ", "go"},
		{"", ""},
	}
	// À faire : passer en sous-tests nommés avec t.Run, et ajouter des cas.
	for _, c := range cas {
		if got := Slugifier(c.entree); got != c.attendu {
			t.Errorf("Slugifier(%q) = %q, attendu %q", c.entree, got, c.attendu)
		}
	}
}

// À faire : BenchmarkSlugifier, FuzzSlugifier, ExampleSlugifier (voir le README).
