// Paquet bases : on revoit les fondamentaux au pas de course.
package bases

// Somme renvoie la somme des entiers du slice.
// Un slice vide (ou nil) doit donner 0.
func Somme(nombres []int) int {
	panic("à faire")
}

// FizzBuzz renvoie les n premiers éléments du jeu FizzBuzz, de 1 à n :
// « Fizz » pour un multiple de 3, « Buzz » pour un multiple de 5,
// « FizzBuzz » pour les deux, sinon le nombre lui-même en texte.
func FizzBuzz(n int) []string {
	panic("à faire")
}

// Moyenne renvoie la moyenne des notes, et false si le slice est vide
// (une moyenne de rien n'a pas de sens : on le signale plutôt que de renvoyer 0).
func Moyenne(notes []float64) (float64, bool) {
	panic("à faire")
}

// CompterMots compte les occurrences de chaque mot, sans tenir compte de la casse.
// Les mots sont séparés par des espaces (un ou plusieurs).
func CompterMots(texte string) map[string]int {
	panic("à faire")
}

// Inverser renvoie la chaîne à l'envers, caractère par caractère (« café » → « éfac »).
func Inverser(s string) string {
	panic("à faire")
}

// Initiales renvoie les initiales en majuscules d'un nom complet, sans séparateur :
// « jean-luc picard » → « JLP ». Les tirets séparent les mots comme les espaces.
func Initiales(nom string) string {
	panic("à faire")
}
