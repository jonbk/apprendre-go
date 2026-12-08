// Paquet web : la couche HTTP. Elle traduit HTTP en appels au métier, et les
// résultats (ou erreurs) du métier en réponses HTTP. Aucune règle métier ici.
package web

import (
	"log/slog"
	"net/http"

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
	panic("à faire : étape 1")
}

// Un handler a toujours cette signature : on écrit la réponse dans w, et on lit
// la requête dans r. Pas de valeur de retour, contrairement à un contrôleur Symfony.
func (s *serveur) sante(w http.ResponseWriter, r *http.Request) {
	panic("à faire : étape 1")
}

func (s *serveur) listerPrestations(w http.ResponseWriter, r *http.Request) {
	panic("à faire : étape 1")
}

func (s *serveur) listerRendezVous(w http.ResponseWriter, r *http.Request) {
	panic("à faire : étape 2")
}

func (s *serveur) creerRendezVous(w http.ResponseWriter, r *http.Request) {
	panic("à faire : étape 2")
}

func (s *serveur) annulerRendezVous(w http.ResponseWriter, r *http.Request) {
	panic("à faire : étape 2")
}

// ecrireJSON envoie une réponse JSON avec le code donné.
func ecrireJSON(w http.ResponseWriter, statut int, v any) {
	panic("à faire : étape 1")
}

// ecrireErreur traduit une erreur métier en réponse HTTP. C'est le seul endroit
// qui associe erreurs métier et codes HTTP.
func ecrireErreur(w http.ResponseWriter, err error) {
	panic("à faire : étape 2")
}
