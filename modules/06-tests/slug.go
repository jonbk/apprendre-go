// Paquet slug : transformer un titre en identifiant d'URL.
package slug

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Slugifier transforme un titre en slug d'URL :
// « Été 2026 : les Nouveautés ! » → « ete-2026-les-nouveautes ».
// Les accents sont retirés, tout ce qui n'est ni lettre ni chiffre devient un
// tiret, et il n'y a jamais deux tirets de suite, ni au début, ni à la fin.
func Slugifier(titre string) string {
	var b strings.Builder
	// Réserver la place d'avance évite des réallocations : à vérifier au benchmark.
	b.Grow(len(titre))

	// La forme NFD décompose « é » en « e » suivi d'un accent combinant. Il suffit
	// ensuite d'ignorer les accents (catégorie Unicode Mn) pour retirer les accents.
	tiretEnAttente := false
	for _, r := range norm.NFD.String(titre) {
		switch {
		case unicode.Is(unicode.Mn, r):
			continue
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			// On ne place le tiret qu'au moment d'écrire le caractère suivant :
			// ainsi, jamais de tiret au début, à la fin, ni deux de suite.
			if tiretEnAttente && b.Len() > 0 {
				b.WriteByte('-')
			}
			tiretEnAttente = false
			b.WriteRune(unicode.ToLower(r))
		default:
			tiretEnAttente = true
		}
	}
	return b.String()
}
