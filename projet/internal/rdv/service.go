package rdv

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Horaires d'ouverture : on accepte les rendez-vous de 9 h à 19 h.
const (
	HeureOuverture = 9
	HeureFermeture = 19
)

// Service porte les règles métier. Il ne connaît le stockage que par l'interface Store.
type Service struct {
	store Store
	// maintenant est injecté : en test, on fige l'horloge au lieu de dépendre de time.Now.
	maintenant func() time.Time
	// mu sérialise les réservations. Sans lui, deux requêtes simultanées pourraient
	// toutes deux vérifier que le créneau est libre, puis toutes deux l'enregistrer.
	// Avec plusieurs instances du serveur, il faudrait une contrainte en base à la place.
	mu sync.Mutex
}

// NouveauService crée le service. Si maintenant est nil, il utilise time.Now.
func NouveauService(store Store, maintenant func() time.Time) *Service {
	if maintenant == nil {
		maintenant = time.Now
	}
	return &Service{store: store, maintenant: maintenant}
}

// Prestations renvoie le catalogue.
func (s *Service) Prestations(ctx context.Context) ([]Prestation, error) {
	return s.store.Prestations(ctx)
}

// Demande est ce que le client envoie pour réserver.
type Demande struct {
	Client       string    `json:"client"`
	PrestationID int64     `json:"prestation_id"`
	Debut        time.Time `json:"debut"`
}

// Reserver vérifie la demande et enregistre le rendez-vous. Erreurs possibles :
//   - *ErrValidation : client vide (« client »), début absent ou passé (« debut »),
//     hors des horaires d'ouverture (« debut ») ;
//   - ErrIntrouvable (emballée) : prestation inconnue ;
//   - ErrConflit : le créneau chevauche un rendez-vous existant.
func (s *Service) Reserver(ctx context.Context, d Demande) (RendezVous, error) {
	client := strings.TrimSpace(d.Client)
	if client == "" {
		return RendezVous{}, &ErrValidation{Champ: "client", Message: "obligatoire"}
	}
	if d.Debut.IsZero() {
		return RendezVous{}, &ErrValidation{Champ: "debut", Message: "obligatoire"}
	}
	if !d.Debut.After(s.maintenant()) {
		return RendezVous{}, &ErrValidation{Champ: "debut", Message: "doit être dans le futur"}
	}

	p, err := s.store.Prestation(ctx, d.PrestationID)
	if err != nil {
		return RendezVous{}, fmt.Errorf("prestation %d : %w", d.PrestationID, err)
	}

	r := RendezVous{
		Client:       client,
		PrestationID: p.ID,
		Debut:        d.Debut,
		Fin:          d.Debut.Add(p.Duree()),
	}
	if !dansLesHoraires(r) {
		return RendezVous{}, &ErrValidation{
			Champ:   "debut",
			Message: fmt.Sprintf("hors des horaires d'ouverture (%d h - %d h)", HeureOuverture, HeureFermeture),
		}
	}

	// Section critique : vérifier puis écrire, sans qu'une autre réservation s'intercale.
	s.mu.Lock()
	defer s.mu.Unlock()

	existants, err := s.store.RendezVousEntre(ctx, r.Debut, r.Fin)
	if err != nil {
		return RendezVous{}, err
	}
	if len(existants) > 0 {
		return RendezVous{}, ErrConflit
	}
	// &r : AjouterRendezVous remplit l'ID dans NOTRE variable.
	if err := s.store.AjouterRendezVous(ctx, &r); err != nil {
		return RendezVous{}, err
	}
	return r, nil
}

// dansLesHoraires vérifie que le rendez-vous tient dans la journée d'ouverture,
// dans le fuseau horaire de sa date de début.
func dansLesHoraires(r RendezVous) bool {
	a, m, j := r.Debut.Date()
	ouverture := time.Date(a, m, j, HeureOuverture, 0, 0, 0, r.Debut.Location())
	fermeture := time.Date(a, m, j, HeureFermeture, 0, 0, 0, r.Debut.Location())
	return !r.Debut.Before(ouverture) && !r.Fin.After(fermeture)
}

// RendezVousDuJour renvoie les rendez-vous du jour donné, de minuit à minuit dans
// le fuseau de `jour`, triés par début.
func (s *Service) RendezVousDuJour(ctx context.Context, jour time.Time) ([]RendezVous, error) {
	a, m, j := jour.Date()
	debut := time.Date(a, m, j, 0, 0, 0, 0, jour.Location())
	// AddDate(0, 0, 1) plutôt que Add(24 * time.Hour) : un jour de changement
	// d'heure dure 23 ou 25 heures.
	return s.store.RendezVousEntre(ctx, debut, debut.AddDate(0, 0, 1))
}

// Annuler supprime un rendez-vous.
func (s *Service) Annuler(ctx context.Context, id int64) error {
	return s.store.SupprimerRendezVous(ctx, id)
}
