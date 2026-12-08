package rappels

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jonbk/apprendre-go/projet/internal/rdv"
	"github.com/jonbk/apprendre-go/projet/internal/stockage"
)

// boiteAuxLettres remplace l'envoi réel : elle retient les rappels « envoyés ».
type boiteAuxLettres struct {
	mu      sync.Mutex
	clients []string
	echecs  int // nombre d'échecs à simuler avant de réussir
}

func (b *boiteAuxLettres) envoyer(_ context.Context, r rdv.RendezVous) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.echecs > 0 {
		b.echecs--
		return errors.New("réseau indisponible")
	}
	b.clients = append(b.clients, r.Client)
	return nil
}

func (b *boiteAuxLettres) recus() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]string(nil), b.clients...)
}

// ajouter crée un rendez-vous de 30 min qui commence dans `dans`.
func ajouter(t *testing.T, m *stockage.Memoire, client string, dans time.Duration) {
	t.Helper()
	debut := time.Now().Add(dans)
	r := rdv.RendezVous{Client: client, PrestationID: 1, Debut: debut, Fin: debut.Add(30 * time.Minute)}
	if err := m.AjouterRendezVous(t.Context(), &r); err != nil {
		t.Fatal(err)
	}
}

func TestEtape5_Verifier(t *testing.T) {
	m := stockage.NouvelleMemoire()
	ajouter(t, m, "déjà commencé", -10*time.Minute)
	ajouter(t, m, "bientôt", 20*time.Minute)
	ajouter(t, m, "plus tard", 3*time.Hour)

	boite := &boiteAuxLettres{}
	rp := &Rappeleur{Store: m, Envoyer: boite.envoyer, Avance: time.Hour}

	n, err := rp.Verifier(t.Context())
	if err != nil || n != 1 {
		t.Fatalf("Verifier = %d, %v ; attendu 1", n, err)
	}
	// Un second passage ne renvoie rien : le rappel est marqué comme envoyé.
	if n, _ := rp.Verifier(t.Context()); n != 0 {
		t.Errorf("second passage : %d rappels, attendu 0", n)
	}
	if got := boite.recus(); len(got) != 1 || got[0] != "bientôt" {
		t.Errorf("rappels reçus = %v", got)
	}
}

func TestEtape5_EchecPuisReussite(t *testing.T) {
	m := stockage.NouvelleMemoire()
	ajouter(t, m, "Ada", 20*time.Minute)
	boite := &boiteAuxLettres{echecs: 1}
	rp := &Rappeleur{Store: m, Envoyer: boite.envoyer, Avance: time.Hour}

	if n, err := rp.Verifier(t.Context()); err != nil || n != 0 {
		t.Errorf("premier passage (échec d'envoi) = %d, %v ; attendu 0, nil", n, err)
	}
	if n, _ := rp.Verifier(t.Context()); n != 1 {
		t.Errorf("après l'échec, le rappel doit repartir : %d", n)
	}
}

// synctest exécute le test dans une « bulle » où l'horloge est simulée : un
// time.Sleep d'une heure s'écoule instantanément, et de façon déterministe.
// C'est idéal pour tester du code qui dépend du temps (Go 1.25+).
func TestEtape5_Tourner(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := stockage.NouvelleMemoire()
		ajouter(t, m, "Ada", 30*time.Minute)
		ajouter(t, m, "Bob", 90*time.Minute)

		boite := &boiteAuxLettres{}
		rp := &Rappeleur{Store: m, Envoyer: boite.envoyer, Avance: time.Hour, Intervalle: 10 * time.Minute}

		ctx, arreter := context.WithCancel(t.Context())
		fini := make(chan error)
		go func() { fini <- rp.Tourner(ctx) }()

		// synctest.Wait attend que toutes les goroutines de la bulle soient bloquées.
		synctest.Wait()
		if got := boite.recus(); len(got) != 1 || got[0] != "Ada" {
			t.Fatalf("au démarrage : %v, attendu [Ada]", got)
		}

		// Bob commence à +90 min : il entre dans la fenêtre d'une heure au tic de +40 min.
		time.Sleep(35 * time.Minute)
		synctest.Wait()
		if got := boite.recus(); len(got) != 1 {
			t.Fatalf("à +35 min : %v, attendu encore [Ada]", got)
		}
		time.Sleep(10 * time.Minute)
		synctest.Wait()
		if got := boite.recus(); len(got) != 2 || got[1] != "Bob" {
			t.Fatalf("à +45 min : %v, attendu [Ada Bob]", got)
		}

		arreter()
		if err := <-fini; err != nil {
			t.Errorf("Tourner doit renvoyer nil après l'arrêt : %v", err)
		}
	})
}
