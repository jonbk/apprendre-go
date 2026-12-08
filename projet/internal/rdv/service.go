package rdv

import (
	"context"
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
	panic("à faire : étape 2")
}

// RendezVousDuJour renvoie les rendez-vous du jour donné, de minuit à minuit dans
// le fuseau de `jour`, triés par début.
func (s *Service) RendezVousDuJour(ctx context.Context, jour time.Time) ([]RendezVous, error) {
	panic("à faire : étape 2")
}

// Annuler supprime un rendez-vous.
func (s *Service) Annuler(ctx context.Context, id int64) error {
	panic("à faire : étape 2")
}
