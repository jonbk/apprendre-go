package stockage

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/jonbk/apprendre-go/projet/internal/rdv"
)

// storeComplet : rdv.Store plus l'ajout de prestations, que les tests utilisent.
// Une interface peut en embarquer une autre.
type storeComplet interface {
	rdv.Store
	AjouterPrestation(ctx context.Context, p *rdv.Prestation) error
}

// Les MÊMES tests passent sur les deux implémentations : c'est un « test de
// contrat ». Si SQLite se comporte différemment de la mémoire, on le voit ici.

func TestEtape2_ContratMemoire(t *testing.T) {
	testerContrat(t, func(t *testing.T) storeComplet { return NouvelleMemoire() })
}

func TestEtape4_ContratSQLite(t *testing.T) {
	testerContrat(t, func(t *testing.T) storeComplet {
		// t.TempDir() crée un dossier supprimé automatiquement à la fin du test.
		s, err := OuvrirSQLite(t.Context(), filepath.Join(t.TempDir(), "test.sqlite"))
		if err != nil {
			t.Fatal(err)
		}
		// t.Cleanup : l'équivalent de tearDown, enregistré au plus près de la ressource.
		t.Cleanup(func() { s.Fermer() })
		return s
	})
}

func testerContrat(t *testing.T, nouveau func(t *testing.T) storeComplet) {
	h := func(heure, minute int) time.Time {
		return time.Date(2030, 1, 7, heure, minute, 0, 0, time.UTC)
	}

	t.Run("prestations", func(t *testing.T) {
		s := nouveau(t)
		ctx := t.Context() // un contexte annulé automatiquement à la fin du test (Go 1.24+)
		coupe := rdv.Prestation{Nom: "Coupe", DureeMinutes: 30, PrixCentimes: 2500}
		couleur := rdv.Prestation{Nom: "Couleur", DureeMinutes: 90, PrixCentimes: 6000}
		for _, p := range []*rdv.Prestation{&coupe, &couleur} {
			if err := s.AjouterPrestation(ctx, p); err != nil {
				t.Fatal(err)
			}
		}
		if coupe.ID == 0 || couleur.ID == 0 || coupe.ID == couleur.ID {
			t.Fatalf("IDs non attribués : %d et %d", coupe.ID, couleur.ID)
		}

		liste, err := s.Prestations(ctx)
		if err != nil || len(liste) != 2 || liste[0] != coupe || liste[1] != couleur {
			t.Errorf("Prestations = %+v, %v", liste, err)
		}
		if p, err := s.Prestation(ctx, couleur.ID); err != nil || p != couleur {
			t.Errorf("Prestation(%d) = %+v, %v", couleur.ID, p, err)
		}
		if _, err := s.Prestation(ctx, 999); !errors.Is(err, rdv.ErrIntrouvable) {
			t.Errorf("Prestation(999) : err = %v, attendu ErrIntrouvable", err)
		}
	})

	t.Run("rendez-vous", func(t *testing.T) {
		s := nouveau(t)
		ctx := t.Context()
		p := rdv.Prestation{Nom: "Coupe", DureeMinutes: 30, PrixCentimes: 2500}
		if err := s.AjouterPrestation(ctx, &p); err != nil {
			t.Fatal(err)
		}

		a := rdv.RendezVous{Client: "Ada", PrestationID: p.ID, Debut: h(10, 0), Fin: h(10, 30)}
		b := rdv.RendezVous{Client: "Bob", PrestationID: p.ID, Debut: h(9, 0), Fin: h(9, 30)}
		for _, r := range []*rdv.RendezVous{&a, &b} {
			if err := s.AjouterRendezVous(ctx, r); err != nil {
				t.Fatal(err)
			}
		}
		if a.ID == 0 || b.ID == 0 || a.ID == b.ID {
			t.Fatalf("IDs non attribués : %d et %d", a.ID, b.ID)
		}

		tous, err := s.RendezVousEntre(ctx, h(0, 0), h(23, 0))
		if err != nil || len(tous) != 2 {
			t.Fatalf("RendezVousEntre(journée) = %+v, %v", tous, err)
		}
		if tous[0].Client != "Bob" || !tous[0].Debut.Equal(h(9, 0)) || !tous[0].Fin.Equal(h(9, 30)) {
			t.Errorf("le premier doit être Bob à 9 h : %+v", tous[0])
		}

		// [9 h 30, 10 h) touche les deux rendez-vous sans les chevaucher.
		if entre, _ := s.RendezVousEntre(ctx, h(9, 30), h(10, 0)); len(entre) != 0 {
			t.Errorf("créneau libre entre les deux, reçu %+v", entre)
		}
		if entre, _ := s.RendezVousEntre(ctx, h(10, 15), h(11, 0)); len(entre) != 1 || entre[0].ID != a.ID {
			t.Errorf("10 h 15 - 11 h chevauche Ada : %+v", entre)
		}
		if vide, err := s.RendezVousEntre(ctx, h(15, 0), h(16, 0)); err != nil || vide == nil {
			t.Errorf("un résultat vide doit être un slice vide, pas nil (JSON [] et non null) : %v, %v", vide, err)
		}

		if err := s.MarquerRappelEnvoye(ctx, a.ID); err != nil {
			t.Fatal(err)
		}
		apres, _ := s.RendezVousEntre(ctx, h(10, 0), h(10, 30))
		if len(apres) != 1 || !apres[0].RappelEnvoye {
			t.Errorf("RappelEnvoye non enregistré : %+v", apres)
		}

		if err := s.SupprimerRendezVous(ctx, b.ID); err != nil {
			t.Fatal(err)
		}
		if err := s.SupprimerRendezVous(ctx, b.ID); !errors.Is(err, rdv.ErrIntrouvable) {
			t.Errorf("double suppression : err = %v, attendu ErrIntrouvable", err)
		}
		if err := s.MarquerRappelEnvoye(ctx, 999); !errors.Is(err, rdv.ErrIntrouvable) {
			t.Errorf("MarquerRappelEnvoye(999) : err = %v, attendu ErrIntrouvable", err)
		}
		if restants, _ := s.RendezVousEntre(ctx, h(0, 0), h(23, 0)); len(restants) != 1 {
			t.Errorf("après suppression : %+v", restants)
		}
	})
}
