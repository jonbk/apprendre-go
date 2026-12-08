// Paquet interfaces : interfaces implicites, embedding et switch sur le type.
package interfaces

import (
	"time"
)

// Forme est satisfaite par tout type qui sait donner son aire et son nom.
type Forme interface {
	Aire() float64
	Nom() string
}

// Rectangle et Cercle n'écrivent nulle part « implements Forme ».
type Rectangle struct {
	Largeur, Hauteur float64
}

type Cercle struct {
	Rayon float64
}

// Vérification à la compilation : si Rectangle perd une méthode de Forme, ces
// lignes ne compilent plus. « _ » veut dire qu'on jette la variable.
var (
	_ Forme = Rectangle{}
	_ Forme = Cercle{}
)

func (r Rectangle) Aire() float64 {
	panic("à faire")
}
func (r Rectangle) Nom() string {
	panic("à faire")
}

// String fait de Rectangle un fmt.Stringer : « rectangle 2x3 ».
// %g affiche un float sans zéros inutiles (2 et non 2.000000).
func (r Rectangle) String() string {
	panic("à faire")
}

func (c Cercle) Aire() float64 {
	panic("à faire")
}
func (c Cercle) Nom() string {
	panic("à faire")
}

// AireTotale additionne les aires de formes de n'importe quel type.
func AireTotale(formes []Forme) float64 {
	panic("à faire")
}

// PlusGrande renvoie la forme d'aire maximale, et false si la liste est vide.
func PlusGrande(formes []Forme) (Forme, bool) {
	panic("à faire")
}

// Decrire renvoie une description selon le type réel de la valeur :
//   - un int           → « entier 42 »
//   - une string       → « texte "abc" »  (%q ajoute les guillemets)
//   - une Forme        → « forme cercle »
//   - nil              → « rien »
//   - tout le reste    → « inconnu »
func Decrire(v any) string {
	panic("à faire")
}

// Horodatage est fait pour être embarqué dans d'autres structs.
type Horodatage struct {
	CreeLe time.Time
}

// Depuis renvoie le temps écoulé depuis la création, mesuré à l'instant maintenant.
// On passe « maintenant » en paramètre plutôt que d'appeler time.Now() :
// le code devient testable sans dépendre de l'horloge.
func (h Horodatage) Depuis(maintenant time.Time) time.Duration {
	panic("à faire")
}

// Note embarque Horodatage : elle hérite de son champ CreeLe et de sa méthode Depuis.
type Note struct {
	Horodatage
	Texte string
}

// NouvelleNote crée une note datée de l'instant donné.
func NouvelleNote(texte string, creeLe time.Time) Note {
	panic("à faire")
}
