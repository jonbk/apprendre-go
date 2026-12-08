package web

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jonbk/apprendre-go/projet/internal/rdv"
	"github.com/jonbk/apprendre-go/projet/internal/stockage"
)

// nouveauTest prépare un serveur avec deux prestations, et une horloge figée au
// lundi 7 janvier 2030 à 8 h.
func nouveauTest(t *testing.T, opts Options) http.Handler {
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
	horloge := func() time.Time { return time.Date(2030, 1, 7, 8, 0, 0, 0, time.UTC) }
	return NouveauServeur(rdv.NouveauService(m, horloge), opts)
}

// appeler envoie une requête au handler, sans réseau : httptest.NewRecorder
// joue le rôle du client et enregistre la réponse.
func appeler(t *testing.T, h http.Handler, methode, chemin, corps string, entetes ...string) *httptest.ResponseRecorder {
	t.Helper()
	var body io.Reader
	if corps != "" {
		body = strings.NewReader(corps)
	}
	req := httptest.NewRequest(methode, chemin, body)
	for i := 0; i+1 < len(entetes); i += 2 {
		req.Header.Set(entetes[i], entetes[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// decoder lit le corps JSON de la réponse dans une valeur du type demandé.
// Une fonction générique : decoder[[]rdv.Prestation](t, rec).
func decoder[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("corps JSON illisible %q : %v", rec.Body.String(), err)
	}
	return v
}

func verifierStatut(t *testing.T, rec *httptest.ResponseRecorder, attendu int) {
	t.Helper()
	if rec.Code != attendu {
		t.Errorf("statut = %d, attendu %d ; corps : %s", rec.Code, attendu, rec.Body.String())
	}
}

// ─── Étape 1 ───────────────────────────────────────────────────────────────

func TestEtape1_Sante(t *testing.T) {
	rec := appeler(t, nouveauTest(t, Options{}), "GET", "/sante", "")
	verifierStatut(t, rec, http.StatusOK)
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q", ct)
	}
	if got := decoder[map[string]string](t, rec); got["statut"] != "ok" {
		t.Errorf("corps = %v, attendu {\"statut\":\"ok\"}", got)
	}
}

func TestEtape1_Prestations(t *testing.T) {
	rec := appeler(t, nouveauTest(t, Options{}), "GET", "/prestations", "")
	verifierStatut(t, rec, http.StatusOK)
	liste := decoder[[]rdv.Prestation](t, rec)
	if len(liste) != 2 || liste[0].Nom != "Coupe" || liste[1].DureeMinutes != 90 {
		t.Errorf("prestations = %+v", liste)
	}
	// Les noms des champs JSON sont fixés par les étiquettes de la struct.
	if !strings.Contains(rec.Body.String(), `"duree_minutes":30`) {
		t.Errorf("JSON brut = %s", rec.Body.String())
	}
}

func TestEtape1_MethodeNonAutorisee(t *testing.T) {
	// Le routeur sait que /prestations n'existe qu'en GET : il répond 405 seul.
	rec := appeler(t, nouveauTest(t, Options{}), "DELETE", "/prestations", "")
	verifierStatut(t, rec, http.StatusMethodNotAllowed)
}

// ─── Étape 2 ───────────────────────────────────────────────────────────────

func TestEtape2_CreerRendezVous(t *testing.T) {
	h := nouveauTest(t, Options{})
	rec := appeler(t, h, "POST", "/rendez-vous",
		`{"client":"Ada","prestation_id":2,"debut":"2030-01-07T10:00:00Z"}`)
	verifierStatut(t, rec, http.StatusCreated)
	cree := decoder[rdv.RendezVous](t, rec)
	if cree.ID == 0 || !cree.Fin.Equal(time.Date(2030, 1, 7, 11, 30, 0, 0, time.UTC)) {
		t.Errorf("créé = %+v", cree)
	}
	if loc := rec.Header().Get("Location"); loc != "/rendez-vous/1" {
		t.Errorf("Location = %q", loc)
	}

	cas := []struct {
		nom    string
		corps  string
		statut int
	}{
		{"JSON cassé", `{"client":`, http.StatusBadRequest},
		{"champ inconnu", `{"client":"Bob","prestation":1,"debut":"2030-01-07T14:00:00Z"}`, http.StatusBadRequest},
		{"validation", `{"client":"","prestation_id":1,"debut":"2030-01-07T14:00:00Z"}`, http.StatusUnprocessableEntity},
		{"prestation inconnue", `{"client":"Bob","prestation_id":9,"debut":"2030-01-07T14:00:00Z"}`, http.StatusNotFound},
		{"conflit", `{"client":"Bob","prestation_id":1,"debut":"2030-01-07T11:00:00Z"}`, http.StatusConflict},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			rec := appeler(t, h, "POST", "/rendez-vous", c.corps)
			verifierStatut(t, rec, c.statut)
			if corps := decoder[map[string]string](t, rec); corps["erreur"] == "" {
				t.Errorf("une erreur doit avoir un champ \"erreur\" : %v", corps)
			}
		})
	}

	rec = appeler(t, h, "POST", "/rendez-vous", `{"client":"","prestation_id":1,"debut":"2030-01-07T14:00:00Z"}`)
	if corps := decoder[map[string]string](t, rec); corps["champ"] != "client" {
		t.Errorf("une 422 doit indiquer le champ : %v", corps)
	}
}

func TestEtape2_ListerEtAnnuler(t *testing.T) {
	h := nouveauTest(t, Options{})
	for _, debut := range []string{"2030-01-07T15:00:00Z", "2030-01-07T09:00:00Z", "2030-01-08T09:00:00Z"} {
		rec := appeler(t, h, "POST", "/rendez-vous", `{"client":"Ada","prestation_id":1,"debut":"`+debut+`"}`)
		verifierStatut(t, rec, http.StatusCreated)
	}

	rec := appeler(t, h, "GET", "/rendez-vous?jour=2030-01-07", "")
	verifierStatut(t, rec, http.StatusOK)
	jour := decoder[[]rdv.RendezVous](t, rec)
	if len(jour) != 2 || jour[0].Debut.Hour() != 9 {
		t.Fatalf("rendez-vous du 7 = %+v", jour)
	}

	rec = appeler(t, h, "GET", "/rendez-vous?jour=2030-02-01", "")
	if strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Errorf("jour vide : %q, attendu [] (et non null)", rec.Body.String())
	}

	verifierStatut(t, appeler(t, h, "GET", "/rendez-vous?jour=demain", ""), http.StatusBadRequest)

	verifierStatut(t, appeler(t, h, "DELETE", "/rendez-vous/1", ""), http.StatusNoContent)
	verifierStatut(t, appeler(t, h, "DELETE", "/rendez-vous/1", ""), http.StatusNotFound)
	verifierStatut(t, appeler(t, h, "DELETE", "/rendez-vous/abc", ""), http.StatusBadRequest)
}

// ─── Étape 3 ───────────────────────────────────────────────────────────────

func TestEtape3_Authentifier(t *testing.T) {
	h := nouveauTest(t, Options{Jeton: "secret"})
	corps := `{"client":"Ada","prestation_id":1,"debut":"2030-01-07T10:00:00Z"}`

	// La lecture reste publique.
	verifierStatut(t, appeler(t, h, "GET", "/prestations", ""), http.StatusOK)

	verifierStatut(t, appeler(t, h, "POST", "/rendez-vous", corps), http.StatusUnauthorized)
	verifierStatut(t, appeler(t, h, "POST", "/rendez-vous", corps, "Authorization", "Bearer faux"), http.StatusUnauthorized)
	verifierStatut(t, appeler(t, h, "POST", "/rendez-vous", corps, "Authorization", "Bearer secret"), http.StatusCreated)
	verifierStatut(t, appeler(t, h, "DELETE", "/rendez-vous/1", ""), http.StatusUnauthorized)
	verifierStatut(t, appeler(t, h, "DELETE", "/rendez-vous/1", "", "Authorization", "Bearer secret"), http.StatusNoContent)
}

func TestEtape3_Recuperer(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	paniqueur := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boum") })

	rec := appeler(t, Recuperer(logger)(paniqueur), "GET", "/", "")
	verifierStatut(t, rec, http.StatusInternalServerError)
	if !strings.Contains(logs.String(), "boum") {
		t.Errorf("le panic doit être journalisé : %s", logs.String())
	}
}

func TestEtape3_Journaliser(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	h := nouveauTest(t, Options{Logger: logger})

	appeler(t, h, "POST", "/rendez-vous", `{"client":"Ada","prestation_id":1,"debut":"2030-01-07T10:00:00Z"}`)

	// Une ligne JSON par requête : on la décode pour vérifier les champs.
	var ligne struct {
		Methode string `json:"methode"`
		Chemin  string `json:"chemin"`
		Statut  int    `json:"statut"`
	}
	if err := json.Unmarshal(logs.Bytes(), &ligne); err != nil {
		t.Fatalf("log illisible %q : %v", logs.String(), err)
	}
	if ligne.Methode != "POST" || ligne.Chemin != "/rendez-vous" || ligne.Statut != http.StatusCreated {
		t.Errorf("log = %+v", ligne)
	}
}
