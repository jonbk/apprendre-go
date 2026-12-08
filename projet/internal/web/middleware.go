package web

import (
	"crypto/subtle"
	"log/slog"
	"net/http"
	"time"
)

// Middleware enveloppe un handler pour ajouter un comportement avant ou après.
// C'est le même principe que les middlewares PSR-15, sans interface à implémenter.
type Middleware func(http.Handler) http.Handler

// enregistreur enveloppe le ResponseWriter pour retenir le code envoyé : le
// ResponseWriter standard ne permet pas de le relire après coup.
type enregistreur struct {
	// Embedding : enregistreur a toutes les méthodes du ResponseWriter d'origine…
	http.ResponseWriter
	statut int
}

// …sauf WriteHeader, qu'on redéfinit pour retenir le code au passage.
func (e *enregistreur) WriteHeader(statut int) {
	e.statut = statut
	e.ResponseWriter.WriteHeader(statut)
}

// Journaliser écrit une ligne de log par requête : méthode, chemin, statut, durée.
func Journaliser(logger *slog.Logger) Middleware {
	return func(suivant http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			debut := time.Now()
			// Si le handler écrit le corps sans appeler WriteHeader, le code est 200.
			e := &enregistreur{ResponseWriter: w, statut: http.StatusOK}
			suivant.ServeHTTP(e, r)
			// slog : des logs structurés, en paires clé-valeur, au lieu d'une phrase à parser.
			logger.InfoContext(r.Context(), "requête",
				"methode", r.Method,
				"chemin", r.URL.Path,
				"statut", e.statut,
				"duree", time.Since(debut),
			)
		})
	}
}

// Recuperer transforme un panic dans un handler en réponse 500 et en log
// d'erreur. Sans lui, net/http rattrape le panic mais coupe la connexion sans réponse.
func Recuperer(logger *slog.Logger) Middleware {
	return func(suivant http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if v := recover(); v != nil {
					logger.ErrorContext(r.Context(), "panic dans un handler", "valeur", v, "chemin", r.URL.Path)
					ecrireJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "erreur interne"})
				}
			}()
			suivant.ServeHTTP(w, r)
		})
	}
}

// Authentifier exige l'en-tête « Authorization: Bearer <jeton> ».
// Avec un jeton vide, il laisse tout passer.
func Authentifier(jeton string) Middleware {
	return func(suivant http.Handler) http.Handler {
		if jeton == "" {
			return suivant
		}
		attendu := []byte("Bearer " + jeton)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			recu := []byte(r.Header.Get("Authorization"))
			// Comparaison en temps constant : un == s'arrête au premier caractère
			// différent, et le temps de réponse laisserait deviner le jeton.
			if subtle.ConstantTimeCompare(recu, attendu) != 1 {
				w.Header().Set("WWW-Authenticate", "Bearer")
				ecrireJSON(w, http.StatusUnauthorized, map[string]string{"erreur": "authentification requise"})
				return
			}
			suivant.ServeHTTP(w, r)
		})
	}
}
