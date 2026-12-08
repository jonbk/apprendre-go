// Paquet stockage : les implémentations de rdv.Store.
package stockage

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/jonbk/apprendre-go/projet/internal/rdv"
)

// Memoire garde tout en mémoire. Parfait pour les tests et pour démarrer, mais
// tout est perdu à l'arrêt du programme.
type Memoire struct {
	// RWMutex : plusieurs lecteurs en même temps, OU un seul écrivain.
	// Le serveur HTTP traite les requêtes en parallèle : sans verrou, deux
	// requêtes écriraient dans les mêmes maps en même temps.
	mu          sync.RWMutex
	prestations map[int64]rdv.Prestation
	rendezVous  map[int64]rdv.RendezVous
	// Un compteur par « table », comme l'AUTOINCREMENT de SQLite.
	dernierePrestation int64
	dernierRendezVous  int64
}

// Vérification à la compilation : *Memoire satisfait rdv.Store.
var _ rdv.Store = (*Memoire)(nil)

// NouvelleMemoire crée un stockage vide.
func NouvelleMemoire() *Memoire {
	return &Memoire{
		prestations: make(map[int64]rdv.Prestation),
		rendezVous:  make(map[int64]rdv.RendezVous),
	}
}

// AjouterPrestation enregistre une prestation et remplit son ID.
// Elle ne fait pas partie de rdv.Store : le métier n'en a pas besoin, seuls le
// démarrage et les tests en ont l'usage.
func (m *Memoire) AjouterPrestation(_ context.Context, p *rdv.Prestation) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.dernierePrestation++
	p.ID = m.dernierePrestation
	m.prestations[p.ID] = *p // *p : on stocke une copie de la valeur pointée
	return nil
}

func (m *Memoire) Prestations(_ context.Context) ([]rdv.Prestation, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	// L'ordre d'une map est aléatoire : on collecte puis on trie.
	liste := make([]rdv.Prestation, 0, len(m.prestations))
	for _, p := range m.prestations {
		liste = append(liste, p)
	}
	slices.SortFunc(liste, func(a, b rdv.Prestation) int { return cmp.Compare(a.ID, b.ID) })
	return liste, nil
}

func (m *Memoire) Prestation(_ context.Context, id int64) (rdv.Prestation, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.prestations[id]
	if !ok {
		return rdv.Prestation{}, fmt.Errorf("prestation %d : %w", id, rdv.ErrIntrouvable)
	}
	return p, nil
}

func (m *Memoire) RendezVousEntre(_ context.Context, debut, fin time.Time) ([]rdv.RendezVous, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	creneau := rdv.RendezVous{Debut: debut, Fin: fin}
	// Initialisé non nil : encodé en JSON, un slice nil donne null, un slice vide donne [].
	liste := []rdv.RendezVous{}
	for _, r := range m.rendezVous {
		if r.Chevauche(creneau) {
			liste = append(liste, r)
		}
	}
	slices.SortFunc(liste, func(a, b rdv.RendezVous) int { return a.Debut.Compare(b.Debut) })
	return liste, nil
}

func (m *Memoire) AjouterRendezVous(_ context.Context, r *rdv.RendezVous) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.dernierRendezVous++
	r.ID = m.dernierRendezVous
	m.rendezVous[r.ID] = *r
	return nil
}

func (m *Memoire) SupprimerRendezVous(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.rendezVous[id]; !ok {
		return fmt.Errorf("rendez-vous %d : %w", id, rdv.ErrIntrouvable)
	}
	delete(m.rendezVous, id)
	return nil
}

func (m *Memoire) MarquerRappelEnvoye(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.rendezVous[id]
	if !ok {
		return fmt.Errorf("rendez-vous %d : %w", id, rdv.ErrIntrouvable)
	}
	// Une map renvoie une COPIE de la valeur : on modifie la copie, puis on la
	// réécrit. m.rendezVous[id].RappelEnvoye = true ne compile pas.
	r.RappelEnvoye = true
	m.rendezVous[id] = r
	return nil
}
