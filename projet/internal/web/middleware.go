package web

import (
	"log/slog"
	"net/http"
)

// Middleware enveloppe un handler pour ajouter un comportement avant ou après.
// C'est le même principe que les middlewares PSR-15, sans interface à implémenter.
type Middleware func(http.Handler) http.Handler

// Journaliser écrit une ligne de log par requête : méthode, chemin, statut, durée.
func Journaliser(logger *slog.Logger) Middleware {
	panic("à faire : étape 3")
}

// Recuperer transforme un panic dans un handler en réponse 500 et en log
// d'erreur. Sans lui, net/http rattrape le panic mais coupe la connexion sans réponse.
func Recuperer(logger *slog.Logger) Middleware {
	panic("à faire : étape 3")
}

// Authentifier exige l'en-tête « Authorization: Bearer <jeton> ».
// Avec un jeton vide, il laisse tout passer.
func Authentifier(jeton string) Middleware {
	panic("à faire : étape 3")
}
