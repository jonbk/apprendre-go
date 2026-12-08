// Paquet bases : on revoit les fondamentaux au pas de course.
package bases

import (
	"strconv"
	"strings"
)

// Somme renvoie la somme des entiers du slice.
// Un slice vide (ou nil) doit donner 0.
func Somme(nombres []int) int {
	total := 0
	// range renvoie l'indice puis la valeur ; « _ » ignore l'indice.
	for _, n := range nombres {
		total += n
	}
	return total
}

// FizzBuzz renvoie les n premiers éléments du jeu FizzBuzz, de 1 à n :
// « Fizz » pour un multiple de 3, « Buzz » pour un multiple de 5,
// « FizzBuzz » pour les deux, sinon le nombre lui-même en texte.
func FizzBuzz(n int) []string {
	// make([]string, 0, n) crée un slice vide, mais réserve déjà la place pour
	// n éléments : append n'aura pas à réallouer en cours de route.
	resultat := make([]string, 0, n)
	for i := 1; i <= n; i++ {
		// Un switch sans expression remplace une suite de if / else if.
		// Pas de break : un case ne déborde jamais sur le suivant.
		switch {
		case i%15 == 0:
			resultat = append(resultat, "FizzBuzz")
		case i%3 == 0:
			resultat = append(resultat, "Fizz")
		case i%5 == 0:
			resultat = append(resultat, "Buzz")
		default:
			// strconv.Itoa : entier vers texte. Il n'y a aucune conversion implicite.
			resultat = append(resultat, strconv.Itoa(i))
		}
	}
	return resultat
}

// Moyenne renvoie la moyenne des notes, et false si le slice est vide
// (une moyenne de rien n'a pas de sens : on le signale plutôt que de renvoyer 0).
func Moyenne(notes []float64) (float64, bool) {
	if len(notes) == 0 {
		return 0, false
	}
	var total float64
	for _, n := range notes {
		total += n
	}
	// len() renvoie un int : il faut le convertir explicitement en float64.
	return total / float64(len(notes)), true
}

// CompterMots compte les occurrences de chaque mot, sans tenir compte de la casse.
// Les mots sont séparés par des espaces (un ou plusieurs).
func CompterMots(texte string) map[string]int {
	// Une map doit être initialisée avant qu'on y écrive : écrire dans une map
	// nil provoque un panic. make() ou le littéral map[string]int{} suffisent.
	compte := make(map[string]int)
	for _, mot := range strings.Fields(strings.ToLower(texte)) {
		// Lire une clé absente renvoie la valeur zéro (0) : ++ marche directement.
		compte[mot]++
	}
	return compte
}

// Inverser renvoie la chaîne à l'envers, caractère par caractère (« café » → « éfac »).
func Inverser(s string) string {
	// Convertir en []rune découpe la chaîne en caractères Unicode, et non en octets.
	runes := []rune(s)
	// Une boucle for à deux variables, et l'échange en une seule affectation.
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Initiales renvoie les initiales en majuscules d'un nom complet, sans séparateur :
// « jean-luc picard » → « JLP ». Les tirets séparent les mots comme les espaces.
func Initiales(nom string) string {
	// strings.Builder est l'outil efficace pour construire une chaîne morceau par
	// morceau. Concaténer avec + recopierait toute la chaîne à chaque fois.
	var b strings.Builder
	// FieldsFunc découpe selon une fonction de notre choix. Ici on passe une
	// fonction anonyme (une closure), l'équivalent de fn($r) => … en PHP.
	mots := strings.FieldsFunc(nom, func(r rune) bool {
		return r == ' ' || r == '-'
	})
	for _, mot := range mots {
		premiere := []rune(mot)[0]
		b.WriteString(strings.ToUpper(string(premiere)))
	}
	return b.String()
}
