// Paquet erreurs : les erreurs comme valeurs, l'emballage, defer et recover.
package erreurs

import (
	"errors"
)

// ErrIntrouvable est une sentinelle : par convention, son nom commence par Err.
var ErrIntrouvable = errors.New("introuvable")

// ErrValidation porte le détail d'une donnée invalide.
type ErrValidation struct {
	Champ   string
	Message string
}

// Error fait de *ErrValidation une erreur. L'interface error ne contient que
// cette méthode. Le receveur est un pointeur : c'est donc *ErrValidation (et
// non ErrValidation) qui satisfait error, ce qui compte pour errors.As.
func (e *ErrValidation) Error() string {
	panic("à faire")
}

type Utilisateur struct {
	ID    int
	Nom   string
	Email string
}

// base simule une table : une variable de paquet, initialisée au démarrage.
var base = map[int]Utilisateur{
	1: {ID: 1, Nom: "Ada", Email: "ada@exemple.fr"},
	2: {ID: 2, Nom: "Bob", Email: "bob-sans-arobase"},
}

// Trouver renvoie l'utilisateur, ou une erreur qui emballe ErrIntrouvable avec
// l'identifiant dans le message : « utilisateur 7 : introuvable ».
func Trouver(id int) (Utilisateur, error) {
	panic("à faire")
}

// ValiderEmail renvoie une *ErrValidation sur le champ « email » si l'adresse est
// vide (« obligatoire ») ou ne contient pas de @ (« format invalide »).
func ValiderEmail(email string) error {
	panic("à faire")
}

// ChargerProfil trouve l'utilisateur puis valide son email. Chaque erreur est
// emballée avec le contexte « profil <id> : ».
func ChargerProfil(id int) (Utilisateur, error) {
	panic("à faire")
}

// ValiderInscription vérifie tous les champs et renvoie TOUTES les erreurs d'un coup,
// regroupées avec errors.Join, ou nil si tout va bien.
// Règles : le nom est obligatoire, l'email doit passer ValiderEmail.
func ValiderInscription(nom, email string) error {
	panic("à faire")
}

// Executer appelle f et transforme un éventuel panic en erreur
// « panic rattrapé : <valeur> ». Sans panic, renvoie l'erreur de f.
func Executer(f func() error) (err error) {
	panic("à faire")
}

// Journal enregistre l'ordre d'exécution, pour observer defer.
type Journal struct {
	Lignes []string
}

func (j *Journal) Ecrire(s string) { j.Lignes = append(j.Lignes, s) }

// Traiter écrit « début », puis « traitement », puis « fin » via un defer.
// Avec echec = true, il renvoie une erreur après « début » : « fin » doit être
// écrit quand même.
func Traiter(j *Journal, echec bool) error {
	panic("à faire")
}
