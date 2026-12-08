// Paquet config : la configuration, lue dans les variables d'environnement
// (les « 12 facteurs », comme le .env de Symfony, sans fichier).
package config

import (
	"log/slog"
	"time"
)

type Config struct {
	Adresse           string        // RDV_ADRESSE, par défaut ":8080"
	Base              string        // RDV_BASE : chemin SQLite, ou "memoire" (par défaut "rdv.sqlite")
	Jeton             string        // RDV_JETON : obligatoire
	NiveauLog         slog.Level    // RDV_LOG : debug, info, warn ou error (par défaut info)
	IntervalleRappels time.Duration // RDV_RAPPELS : durée Go, « 5m », « 30s » (par défaut 5m)
}

// Charger lit la configuration. getenv est passé en paramètre (os.Getenv en
// production) : le test fournit ses propres valeurs sans toucher à l'environnement.
// Toutes les erreurs sont renvoyées d'un coup, pour tout corriger en une fois.
func Charger(getenv func(string) string) (Config, error) {
	panic("à faire : étape 6")
}
