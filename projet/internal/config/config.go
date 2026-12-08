// Paquet config : la configuration, lue dans les variables d'environnement
// (les « 12 facteurs », comme le .env de Symfony, sans fichier).
package config

import (
	"errors"
	"fmt"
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
	c := Config{
		Adresse:           valeurOuDefaut(getenv("RDV_ADRESSE"), ":8080"),
		Base:              valeurOuDefaut(getenv("RDV_BASE"), "rdv.sqlite"),
		Jeton:             getenv("RDV_JETON"),
		IntervalleRappels: 5 * time.Minute,
	}
	var erreurs []error

	if c.Jeton == "" {
		erreurs = append(erreurs, errors.New("RDV_JETON est obligatoire"))
	}
	// slog.Level sait se lire depuis du texte (« debug », « WARN »…).
	if v := getenv("RDV_LOG"); v != "" {
		if err := c.NiveauLog.UnmarshalText([]byte(v)); err != nil {
			erreurs = append(erreurs, fmt.Errorf("RDV_LOG : %w", err))
		}
	}
	if v := getenv("RDV_RAPPELS"); v != "" {
		d, err := time.ParseDuration(v)
		switch {
		case err != nil:
			erreurs = append(erreurs, fmt.Errorf("RDV_RAPPELS : %w", err))
		case d <= 0:
			erreurs = append(erreurs, errors.New("RDV_RAPPELS doit être positif"))
		default:
			c.IntervalleRappels = d
		}
	}

	if err := errors.Join(erreurs...); err != nil {
		return Config{}, err
	}
	return c, nil
}

func valeurOuDefaut(valeur, defaut string) string {
	if valeur == "" {
		return defaut
	}
	return valeur
}
