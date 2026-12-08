// Paquet web : la couche HTTP. Elle traduit HTTP en appels au métier, et les
// résultats (ou erreurs) du métier en réponses HTTP. Aucune règle métier ici.
package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/jonbk/apprendre-go/projet/internal/rdv"
)

// Options configure le serveur.
type Options struct {
	// Jeton exigé pour les écritures (étape 3). Vide : pas d'authentification.
	Jeton string
	// Logger pour les middlewares (étape 3). Nil : les logs sont jetés.
	Logger *slog.Logger
}

// serveur regroupe les dépendances des handlers. Il est privé : l'extérieur ne
// voit que le http.Handler renvoyé par NouveauServeur.
type serveur struct {
	svc *rdv.Service
}

// NouveauServeur assemble les routes et les middlewares.
func NouveauServeur(svc *rdv.Service, opts Options) http.Handler {
	s := &serveur{svc: svc}
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}

	// Depuis Go 1.22, le routeur standard comprend la méthode HTTP et les
	// paramètres de chemin : plus besoin de bibliothèque tierce pour une API.
	mux := http.NewServeMux()
	mux.HandleFunc("GET /sante", s.sante)
	mux.HandleFunc("GET /prestations", s.listerPrestations)
	mux.HandleFunc("GET /rendez-vous", s.listerRendezVous)

	// Les écritures passent par l'authentification. Un middleware est une fonction
	// qui prend un http.Handler et en renvoie un autre, qui l'enveloppe.
	auth := Authentifier(opts.Jeton)
	mux.Handle("POST /rendez-vous", auth(http.HandlerFunc(s.creerRendezVous)))
	mux.Handle("DELETE /rendez-vous/{id}", auth(http.HandlerFunc(s.annulerRendezVous)))

	// Les middlewares globaux s'appliquent de l'extérieur vers l'intérieur :
	// Journaliser voit tout, y compris les 500 produites par Recuperer.
	return Journaliser(logger)(Recuperer(logger)(mux))
}

// Un handler a toujours cette signature : on écrit la réponse dans w, et on lit
// la requête dans r. Pas de valeur de retour, contrairement à un contrôleur Symfony.
func (s *serveur) sante(w http.ResponseWriter, r *http.Request) {
	ecrireJSON(w, http.StatusOK, map[string]string{"statut": "ok"})
}

func (s *serveur) listerPrestations(w http.ResponseWriter, r *http.Request) {
	// r.Context() est annulé si le client se déconnecte : on le passe au métier.
	liste, err := s.svc.Prestations(r.Context())
	if err != nil {
		ecrireErreur(w, err)
		return // ne jamais oublier le return après avoir écrit une erreur
	}
	ecrireJSON(w, http.StatusOK, liste)
}

func (s *serveur) listerRendezVous(w http.ResponseWriter, r *http.Request) {
	jour := time.Now()
	// r.URL.Query().Get : le $_GET de Go. Une chaîne vide si absent.
	if param := r.URL.Query().Get("jour"); param != "" {
		var err error
		// time.DateOnly vaut "2006-01-02" : le format de date par l'exemple.
		jour, err = time.Parse(time.DateOnly, param)
		if err != nil {
			ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": "jour : format attendu AAAA-MM-JJ"})
			return
		}
	}
	liste, err := s.svc.RendezVousDuJour(r.Context(), jour)
	if err != nil {
		ecrireErreur(w, err)
		return
	}
	ecrireJSON(w, http.StatusOK, liste)
}

func (s *serveur) creerRendezVous(w http.ResponseWriter, r *http.Request) {
	// On limite la taille du corps : sans ça, un client peut envoyer 10 Go.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var d rdv.Demande
	dec := json.NewDecoder(r.Body)
	// Refuser les champs inconnus attrape les fautes de frappe du client.
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": "JSON invalide : " + err.Error()})
		return
	}

	cree, err := s.svc.Reserver(r.Context(), d)
	if err != nil {
		ecrireErreur(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/rendez-vous/%d", cree.ID))
	ecrireJSON(w, http.StatusCreated, cree)
}

func (s *serveur) annulerRendezVous(w http.ResponseWriter, r *http.Request) {
	// PathValue lit le {id} de la route « DELETE /rendez-vous/{id} ».
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": "id : entier attendu"})
		return
	}
	if err := s.svc.Annuler(r.Context(), id); err != nil {
		ecrireErreur(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ecrireJSON envoie une réponse JSON avec le code donné.
func ecrireJSON(w http.ResponseWriter, statut int, v any) {
	// L'ordre compte : les en-têtes d'abord, puis WriteHeader, puis le corps.
	// Après le premier octet du corps, les en-têtes sont partis et ne changent plus.
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statut)
	// L'erreur d'encodage est ignorée : le code est déjà parti, on ne peut plus
	// rien signaler au client. En production, on la journaliserait.
	_ = json.NewEncoder(w).Encode(v)
}

// ecrireErreur traduit une erreur métier en réponse HTTP. C'est le seul endroit
// qui associe erreurs métier et codes HTTP.
func ecrireErreur(w http.ResponseWriter, err error) {
	var ev *rdv.ErrValidation
	switch {
	case errors.As(err, &ev):
		ecrireJSON(w, http.StatusUnprocessableEntity, map[string]string{"erreur": ev.Message, "champ": ev.Champ})
	case errors.Is(err, rdv.ErrIntrouvable):
		ecrireJSON(w, http.StatusNotFound, map[string]string{"erreur": err.Error()})
	case errors.Is(err, rdv.ErrConflit):
		ecrireJSON(w, http.StatusConflict, map[string]string{"erreur": err.Error()})
	default:
		// Erreur inattendue : on ne divulgue pas le détail technique au client.
		ecrireJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "erreur interne"})
	}
}
