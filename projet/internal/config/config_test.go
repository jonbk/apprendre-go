package config

import (
	"log/slog"
	"strings"
	"testing"
	"time"
)

// env fabrique une fonction getenv à partir d'une map.
func env(valeurs map[string]string) func(string) string {
	return func(cle string) string { return valeurs[cle] }
}

func TestEtape6_Defauts(t *testing.T) {
	c, err := Charger(env(map[string]string{"RDV_JETON": "s3cret"}))
	if err != nil {
		t.Fatal(err)
	}
	attendu := Config{Adresse: ":8080", Base: "rdv.sqlite", Jeton: "s3cret", NiveauLog: slog.LevelInfo, IntervalleRappels: 5 * time.Minute}
	// Deux structs sont comparables avec == si tous leurs champs le sont.
	if c != attendu {
		t.Errorf("config = %+v\nattendu  %+v", c, attendu)
	}
}

func TestEtape6_Valeurs(t *testing.T) {
	c, err := Charger(env(map[string]string{
		"RDV_JETON": "x", "RDV_ADRESSE": "127.0.0.1:9000", "RDV_BASE": "memoire",
		"RDV_LOG": "debug", "RDV_RAPPELS": "30s",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Adresse != "127.0.0.1:9000" || c.Base != "memoire" || c.NiveauLog != slog.LevelDebug || c.IntervalleRappels != 30*time.Second {
		t.Errorf("config = %+v", c)
	}
}

func TestEtape6_Erreurs(t *testing.T) {
	_, err := Charger(env(map[string]string{"RDV_LOG": "bavard", "RDV_RAPPELS": "-1m"}))
	if err == nil {
		t.Fatal("attendu des erreurs")
	}
	// Les trois problèmes doivent être signalés ensemble.
	for _, morceau := range []string{"RDV_JETON", "RDV_LOG", "RDV_RAPPELS"} {
		if !strings.Contains(err.Error(), morceau) {
			t.Errorf("l'erreur ne mentionne pas %s : %v", morceau, err)
		}
	}
}
