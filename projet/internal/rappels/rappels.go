// Paquet rappels : une tâche de fond qui prévient les clients avant leur rendez-vous.
// En PHP, ce serait une commande lancée par cron, ou un worker Messenger.
// En Go, c'est une goroutine dans le même binaire que le serveur.
package rappels

import (
	"context"
	"log/slog"
	"time"

	"github.com/jonbk/apprendre-go/projet/internal/rdv"
)

// Envoyeur envoie le rappel (SMS, mail…). Un simple type fonction suffit : pas
// besoin d'une interface pour une seule méthode qu'on veut remplacer en test.
type Envoyeur func(ctx context.Context, r rdv.RendezVous) error

// Rappeleur vérifie régulièrement les rendez-vous à venir.
type Rappeleur struct {
	Store   rdv.Store
	Envoyer Envoyeur
	// Avance : on prévient les rendez-vous qui commencent dans moins de Avance.
	Avance time.Duration
	// Intervalle entre deux vérifications.
	Intervalle time.Duration
	Logger     *slog.Logger
}

// Verifier envoie un rappel pour chaque rendez-vous qui commence dans
// [maintenant, maintenant + Avance) et qui n'en a pas encore reçu, puis le
// marque comme envoyé. Renvoie le nombre de rappels envoyés.
func (rp *Rappeleur) Verifier(ctx context.Context) (int, error) {
	maintenant := time.Now()
	limite := maintenant.Add(rp.Avance)
	proches, err := rp.Store.RendezVousEntre(ctx, maintenant, limite)
	if err != nil {
		return 0, err
	}
	envoyes := 0
	for _, r := range proches {
		// RendezVousEntre renvoie aussi ceux qui ont déjà commencé : on les écarte.
		if r.RappelEnvoye || r.Debut.Before(maintenant) || !r.Debut.Before(limite) {
			continue
		}
		if err := rp.Envoyer(ctx, r); err != nil {
			// Un échec d'envoi n'arrête pas la boucle : on réessaiera au prochain tour.
			rp.logger().WarnContext(ctx, "rappel non envoyé", "rendez_vous", r.ID, "erreur", err)
			continue
		}
		if err := rp.Store.MarquerRappelEnvoye(ctx, r.ID); err != nil {
			return envoyes, err
		}
		envoyes++
	}
	return envoyes, nil
}

// Tourner vérifie une première fois tout de suite, puis à chaque Intervalle,
// jusqu'à l'annulation de ctx. Elle renvoie alors nil : un arrêt demandé n'est
// pas une erreur.
func (rp *Rappeleur) Tourner(ctx context.Context) error {
	// Un Ticker envoie l'heure sur son channel C à intervalle régulier.
	ticker := time.NewTicker(rp.Intervalle)
	defer ticker.Stop()

	for {
		if n, err := rp.Verifier(ctx); err != nil {
			rp.logger().ErrorContext(ctx, "vérification des rappels", "erreur", err)
		} else if n > 0 {
			rp.logger().InfoContext(ctx, "rappels envoyés", "nombre", n)
		}

		// On attend le prochain tic OU l'annulation, selon ce qui arrive en premier.
		select {
		case <-ticker.C:
		case <-ctx.Done():
			return nil
		}
	}
}

func (rp *Rappeleur) logger() *slog.Logger {
	if rp.Logger == nil {
		return slog.New(slog.DiscardHandler)
	}
	return rp.Logger
}
