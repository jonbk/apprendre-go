// Le paquet rdv_test (suffixe _test) est un paquet de test EXTERNE : il ne voit
// que ce que rdv exporte, comme un vrai utilisateur. Il peut aussi importer
// stockage, qui importe rdv, sans créer d'import circulaire.
package rdv_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jonbk/apprendre-go/projet/internal/rdv"
	"github.com/jonbk/apprendre-go/projet/internal/stockage"
)

// Lundi 7 janvier 2030 : l'horloge figée des tests.
var maintenant = time.Date(2030, 1, 7, 8, 0, 0, 0, time.UTC)

func a(heure, minute int) time.Time {
	return time.Date(2030, 1, 7, heure, minute, 0, 0, time.UTC)
}

// nouveauService prépare un service avec une coupe (30 min, ID 1) et une
// couleur (90 min, ID 2).
func nouveauService(t *testing.T) *rdv.Service {
	t.Helper()
	m := stockage.NouvelleMemoire()
	for _, p := range []rdv.Prestation{
		{Nom: "Coupe", DureeMinutes: 30, PrixCentimes: 2500},
		{Nom: "Couleur", DureeMinutes: 90, PrixCentimes: 6000},
	} {
		if err := m.AjouterPrestation(t.Context(), &p); err != nil {
			t.Fatal(err)
		}
	}
	return rdv.NouveauService(m, func() time.Time { return maintenant })
}

func TestEtape2_Chevauche(t *testing.T) {
	dixHeures := rdv.RendezVous{Debut: a(10, 0), Fin: a(11, 0)}
	cas := []struct {
		nom        string
		debut, fin time.Time
		attendu    bool
	}{
		{"avant, collé", a(9, 0), a(10, 0), false},
		{"après, collé", a(11, 0), a(12, 0), false},
		{"à cheval sur le début", a(9, 30), a(10, 30), true},
		{"à l'intérieur", a(10, 15), a(10, 45), true},
		{"englobant", a(9, 0), a(12, 0), true},
		{"identique", a(10, 0), a(11, 0), true},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			autre := rdv.RendezVous{Debut: c.debut, Fin: c.fin}
			if got := dixHeures.Chevauche(autre); got != c.attendu {
				t.Errorf("Chevauche = %v, attendu %v", got, c.attendu)
			}
			// La relation doit être symétrique.
			if got := autre.Chevauche(dixHeures); got != c.attendu {
				t.Errorf("Chevauche (sens inverse) = %v, attendu %v", got, c.attendu)
			}
		})
	}
}

func TestEtape2_Reserver(t *testing.T) {
	svc := nouveauService(t)
	ctx := t.Context()

	r, err := svc.Reserver(ctx, rdv.Demande{Client: "  Ada ", PrestationID: 2, Debut: a(10, 0)})
	if err != nil {
		t.Fatalf("Reserver : %v", err)
	}
	if r.ID == 0 || r.Client != "Ada" || !r.Fin.Equal(a(11, 30)) {
		t.Errorf("rendez-vous = %+v (client nettoyé, fin = début + 90 min)", r)
	}

	// Les erreurs de validation : on vérifie le TYPE et le CHAMP, pas le texte.
	validations := []struct {
		nom   string
		d     rdv.Demande
		champ string
	}{
		{"client vide", rdv.Demande{Client: " ", PrestationID: 1, Debut: a(14, 0)}, "client"},
		{"début absent", rdv.Demande{Client: "Bob", PrestationID: 1}, "debut"},
		{"début passé", rdv.Demande{Client: "Bob", PrestationID: 1, Debut: a(7, 0)}, "debut"},
		{"avant l'ouverture", rdv.Demande{Client: "Bob", PrestationID: 1, Debut: a(8, 45)}, "debut"},
		{"déborde la fermeture", rdv.Demande{Client: "Bob", PrestationID: 2, Debut: a(18, 0)}, "debut"},
	}
	for _, v := range validations {
		t.Run(v.nom, func(t *testing.T) {
			_, err := svc.Reserver(ctx, v.d)
			var ev *rdv.ErrValidation
			if !errors.As(err, &ev) || ev.Champ != v.champ {
				t.Errorf("err = %v, attendu une *ErrValidation sur %q", err, v.champ)
			}
		})
	}

	// Pile à la fermeture : 18 h 30 + 30 min = 19 h, accepté.
	if _, err := svc.Reserver(ctx, rdv.Demande{Client: "Bob", PrestationID: 1, Debut: a(18, 30)}); err != nil {
		t.Errorf("18 h 30 - 19 h doit être accepté : %v", err)
	}

	if _, err := svc.Reserver(ctx, rdv.Demande{Client: "Bob", PrestationID: 42, Debut: a(14, 0)}); !errors.Is(err, rdv.ErrIntrouvable) {
		t.Errorf("prestation inconnue : err = %v, attendu ErrIntrouvable", err)
	}

	// Ada occupe 10 h - 11 h 30 : 11 h chevauche, 11 h 30 est libre.
	if _, err := svc.Reserver(ctx, rdv.Demande{Client: "Bob", PrestationID: 1, Debut: a(11, 0)}); !errors.Is(err, rdv.ErrConflit) {
		t.Errorf("créneau pris : err = %v, attendu ErrConflit", err)
	}
	if _, err := svc.Reserver(ctx, rdv.Demande{Client: "Bob", PrestationID: 1, Debut: a(11, 30)}); err != nil {
		t.Errorf("11 h 30 est libre : %v", err)
	}
}

func TestEtape2_ReserverEnParallele(t *testing.T) {
	// 50 clients veulent le même créneau au même instant : un seul doit l'obtenir.
	// Lance ce test avec -race.
	svc := nouveauService(t)
	var wg sync.WaitGroup
	var mu sync.Mutex
	reussites := 0
	for range 50 {
		wg.Go(func() {
			_, err := svc.Reserver(context.Background(), rdv.Demande{Client: "X", PrestationID: 1, Debut: a(15, 0)})
			if err == nil {
				mu.Lock()
				reussites++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if reussites != 1 {
		t.Errorf("%d réservations acceptées sur le même créneau, attendu 1", reussites)
	}
}

func TestEtape2_RendezVousDuJourEtAnnuler(t *testing.T) {
	svc := nouveauService(t)
	ctx := t.Context()
	lendemain := a(10, 0).AddDate(0, 0, 1)
	r1, _ := svc.Reserver(ctx, rdv.Demande{Client: "Ada", PrestationID: 1, Debut: a(16, 0)})
	r2, _ := svc.Reserver(ctx, rdv.Demande{Client: "Bob", PrestationID: 1, Debut: a(9, 0)})
	svc.Reserver(ctx, rdv.Demande{Client: "Eve", PrestationID: 1, Debut: lendemain})

	jour, err := svc.RendezVousDuJour(ctx, a(12, 0))
	if err != nil || len(jour) != 2 || jour[0].ID != r2.ID || jour[1].ID != r1.ID {
		t.Fatalf("RendezVousDuJour = %+v, %v ; attendu Bob puis Ada", jour, err)
	}

	if err := svc.Annuler(ctx, r1.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Annuler(ctx, r1.ID); !errors.Is(err, rdv.ErrIntrouvable) {
		t.Errorf("double annulation : err = %v", err)
	}
	if jour, _ := svc.RendezVousDuJour(ctx, a(12, 0)); len(jour) != 1 {
		t.Errorf("après annulation : %+v", jour)
	}
}
