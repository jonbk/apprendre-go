// Paquet interfaces : interfaces implicites, embedding et switch sur le type.
package interfaces

import (
	"fmt"
	"math"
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

func (r Rectangle) Aire() float64 { return r.Largeur * r.Hauteur }
func (r Rectangle) Nom() string   { return "rectangle" }

// String fait de Rectangle un fmt.Stringer : « rectangle 2x3 ».
// %g affiche un float sans zéros inutiles (2 et non 2.000000).
func (r Rectangle) String() string {
	return fmt.Sprintf("rectangle %gx%g", r.Largeur, r.Hauteur)
}

func (c Cercle) Aire() float64 { return math.Pi * c.Rayon * c.Rayon }
func (c Cercle) Nom() string   { return "cercle" }

// AireTotale additionne les aires de formes de n'importe quel type.
func AireTotale(formes []Forme) float64 {
	var total float64
	for _, f := range formes {
		total += f.Aire()
	}
	return total
}

// PlusGrande renvoie la forme d'aire maximale, et false si la liste est vide.
func PlusGrande(formes []Forme) (Forme, bool) {
	if len(formes) == 0 {
		// nil est la valeur zéro d'une interface.
		return nil, false
	}
	plusGrande := formes[0]
	for _, f := range formes[1:] { // formes[1:] : le slice sans son premier élément
		if f.Aire() > plusGrande.Aire() {
			plusGrande = f
		}
	}
	return plusGrande, true
}

// Decrire renvoie une description selon le type réel de la valeur :
//   - un int           → « entier 42 »
//   - une string       → « texte "abc" »  (%q ajoute les guillemets)
//   - une Forme        → « forme cercle »
//   - nil              → « rien »
//   - tout le reste    → « inconnu »
func Decrire(v any) string {
	// any est un alias de interface{} : l'interface sans méthode, que tout type satisfait.
	switch x := v.(type) {
	case nil:
		return "rien"
	case int:
		return fmt.Sprintf("entier %d", x)
	case string:
		return fmt.Sprintf("texte %q", x)
	case Forme:
		// Un case peut nommer une interface : tout type qui la satisfait passe ici.
		return "forme " + x.Nom()
	default:
		return "inconnu"
	}
}

// Horodatage est fait pour être embarqué dans d'autres structs.
type Horodatage struct {
	CreeLe time.Time
}

// Depuis renvoie le temps écoulé depuis la création, mesuré à l'instant maintenant.
// On passe « maintenant » en paramètre plutôt que d'appeler time.Now() :
// le code devient testable sans dépendre de l'horloge.
func (h Horodatage) Depuis(maintenant time.Time) time.Duration {
	return maintenant.Sub(h.CreeLe)
}

// Note embarque Horodatage : elle hérite de son champ CreeLe et de sa méthode Depuis.
type Note struct {
	Horodatage
	Texte string
}

// NouvelleNote crée une note datée de l'instant donné.
func NouvelleNote(texte string, creeLe time.Time) Note {
	// Le champ embarqué porte le nom de son type : Horodatage.
	return Note{Horodatage: Horodatage{CreeLe: creeLe}, Texte: texte}
}
