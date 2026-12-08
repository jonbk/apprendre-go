// Paquet erreurs : les erreurs comme valeurs, l'emballage, defer et recover.
package erreurs

import (
	"errors"
	"fmt"
	"strings"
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
	return e.Champ + " : " + e.Message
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
	u, ok := base[id]
	if !ok {
		// On renvoie la valeur zéro du type avec l'erreur : l'appelant ne doit pas
		// l'utiliser quand err != nil.
		return Utilisateur{}, fmt.Errorf("utilisateur %d : %w", id, ErrIntrouvable)
	}
	return u, nil
}

// ValiderEmail renvoie une *ErrValidation sur le champ « email » si l'adresse est
// vide (« obligatoire ») ou ne contient pas de @ (« format invalide »).
func ValiderEmail(email string) error {
	if email == "" {
		return &ErrValidation{Champ: "email", Message: "obligatoire"}
	}
	if !strings.Contains(email, "@") {
		return &ErrValidation{Champ: "email", Message: "format invalide"}
	}
	// nil signifie « pas d'erreur ».
	return nil
}

// ChargerProfil trouve l'utilisateur puis valide son email. Chaque erreur est
// emballée avec le contexte « profil <id> : ».
func ChargerProfil(id int) (Utilisateur, error) {
	u, err := Trouver(id)
	if err != nil {
		return Utilisateur{}, fmt.Errorf("profil %d : %w", id, err)
	}
	if err := ValiderEmail(u.Email); err != nil {
		return Utilisateur{}, fmt.Errorf("profil %d : %w", id, err)
	}
	return u, nil
}

// ValiderInscription vérifie tous les champs et renvoie TOUTES les erreurs d'un coup,
// regroupées avec errors.Join, ou nil si tout va bien.
// Règles : le nom est obligatoire, l'email doit passer ValiderEmail.
func ValiderInscription(nom, email string) error {
	var erreurs []error
	if strings.TrimSpace(nom) == "" {
		erreurs = append(erreurs, &ErrValidation{Champ: "nom", Message: "obligatoire"})
	}
	if err := ValiderEmail(email); err != nil {
		erreurs = append(erreurs, err)
	}
	// errors.Join renvoie nil si le slice est vide.
	return errors.Join(erreurs...)
}

// Executer appelle f et transforme un éventuel panic en erreur
// « panic rattrapé : <valeur> ». Sans panic, renvoie l'erreur de f.
func Executer(f func() error) (err error) {
	// err est une valeur de retour NOMMÉE : la fonction différée peut la modifier
	// après coup, même pendant un panic.
	defer func() {
		// recover() renvoie nil s'il n'y a pas de panic en cours.
		if r := recover(); r != nil {
			err = fmt.Errorf("panic rattrapé : %v", r)
		}
	}()
	return f()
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
	j.Ecrire("début")
	// Le defer s'exécute à la sortie de Traiter, par n'importe quel return.
	defer j.Ecrire("fin")
	if echec {
		return errors.New("échec du traitement")
	}
	j.Ecrire("traitement")
	return nil
}
