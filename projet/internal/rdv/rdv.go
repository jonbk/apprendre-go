// Paquet rdv : le métier de la prise de rendez-vous, sans HTTP ni base de données.
// C'est le cœur de l'application ; web et stockage en dépendent, jamais l'inverse.
package rdv

import (
	"context"
	"errors"
	"time"
)

// Prestation est un service proposé : une coupe, une couleur…
// Les étiquettes `json:"…"` disent à encoding/json comment nommer les champs.
// Sans elles, le JSON reprendrait les noms Go (« DureeMinutes »).
type Prestation struct {
	ID           int64  `json:"id"`
	Nom          string `json:"nom"`
	DureeMinutes int    `json:"duree_minutes"`
	PrixCentimes int64  `json:"prix_centimes"`
}

// Duree convertit la durée en time.Duration. Multiplier un entier par
// time.Minute oblige à convertir l'entier d'abord : les types ne se mélangent pas.
func (p Prestation) Duree() time.Duration {
	return time.Duration(p.DureeMinutes) * time.Minute
}

// RendezVous occupe le créneau [Debut, Fin) : le début est inclus, la fin exclue.
type RendezVous struct {
	ID           int64     `json:"id"`
	Client       string    `json:"client"`
	PrestationID int64     `json:"prestation_id"`
	Debut        time.Time `json:"debut"`
	Fin          time.Time `json:"fin"`
	// `json:"-"` : ce champ n'apparaît jamais dans le JSON.
	RappelEnvoye bool `json:"-"`
}

// Chevauche dit si deux rendez-vous se recouvrent. Deux créneaux qui se touchent
// (l'un finit à 10 h, l'autre commence à 10 h) ne se chevauchent pas.
func (r RendezVous) Chevauche(autre RendezVous) bool {
	return r.Debut.Before(autre.Fin) && autre.Debut.Before(r.Fin)
}

// Les erreurs métier. La couche web les traduit en codes HTTP ; le métier, lui,
// ne sait rien de HTTP.
var (
	ErrIntrouvable = errors.New("introuvable")
	ErrConflit     = errors.New("créneau déjà pris")
)

// ErrValidation signale une donnée invalide, avec le champ en cause.
type ErrValidation struct {
	Champ   string
	Message string
}

func (e *ErrValidation) Error() string { return e.Champ + " : " + e.Message }

// Store est ce dont le métier a besoin pour stocker ses données. L'interface est
// définie ICI, côté utilisateur, et non dans le paquet stockage : c'est la
// convention Go. La mémoire (étape 2) et SQLite (étape 4) la satisfont, sans
// jamais la mentionner.
type Store interface {
	// Prestations renvoie toutes les prestations, triées par ID.
	Prestations(ctx context.Context) ([]Prestation, error)
	// Prestation renvoie une prestation, ou une erreur qui emballe ErrIntrouvable.
	Prestation(ctx context.Context, id int64) (Prestation, error)
	// RendezVousEntre renvoie les rendez-vous qui chevauchent [debut, fin), triés par début.
	RendezVousEntre(ctx context.Context, debut, fin time.Time) ([]RendezVous, error)
	// AjouterRendezVous enregistre le rendez-vous et remplit son ID.
	AjouterRendezVous(ctx context.Context, r *RendezVous) error
	// SupprimerRendezVous supprime un rendez-vous, ou emballe ErrIntrouvable.
	SupprimerRendezVous(ctx context.Context, id int64) error
	// MarquerRappelEnvoye note que le rappel est parti, ou emballe ErrIntrouvable.
	MarquerRappelEnvoye(ctx context.Context, id int64) error
}
