// Tout fichier Go commence par le nom de son paquet. « main » est spécial :
// c'est celui qui produit un exécutable.
package main

// Les imports de la bibliothèque standard n'ont pas de domaine devant.
// Un import inutilisé est une erreur de compilation, pas un simple avertissement.
import (
	"fmt"
	"os"
)

// main est le point d'entrée, sans argument ni valeur de retour.
func main() {
	// := déclare une variable et en déduit le type (ici string).
	nom := "le monde"

	// os.Args est un slice de chaînes : os.Args[0] est le nom du programme,
	// les arguments suivent. len() donne la longueur, comme count() en PHP.
	if len(os.Args) > 1 {
		nom = os.Args[1]
	}

	// Printf utilise des verbes de format, comme sprintf en PHP.
	fmt.Printf("Bonjour, %s !\n", nom)
}
