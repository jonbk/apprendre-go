// La commande rdv assemble tout : configuration, stockage, métier, HTTP et
// rappels. Par convention, les exécutables d'un module vivent dans cmd/<nom>/.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jonbk/apprendre-go/projet/internal/config"
	"github.com/jonbk/apprendre-go/projet/internal/rappels"
	"github.com/jonbk/apprendre-go/projet/internal/rdv"
	"github.com/jonbk/apprendre-go/projet/internal/stockage"
	"github.com/jonbk/apprendre-go/projet/internal/web"
)

// main reste minuscule : tout le travail est dans lancer, qui renvoie une erreur.
// Seul main décide de quitter avec un code de sortie.
func main() {
	if err := lancer(); err != nil {
		fmt.Fprintln(os.Stderr, "erreur :", err)
		os.Exit(1)
	}
}

// storeComplet : ce que le démarrage attend d'un stockage.
type storeComplet interface {
	rdv.Store
	AjouterPrestation(ctx context.Context, p *rdv.Prestation) error
}

func lancer() error {
	cfg, err := config.Charger(os.Getenv)
	if err != nil {
		return err
	}

	// Logs en JSON sur la sortie standard : lisibles par Loki, OpenObserve, Datadog…
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.NiveauLog}))

	// Ce contexte est annulé à la réception de SIGINT (Ctrl+C) ou de SIGTERM
	// (docker stop, Kubernetes). C'est le signal de l'arrêt propre.
	ctx, arreter := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer arreter()

	var store storeComplet
	if cfg.Base == "memoire" {
		store = stockage.NouvelleMemoire()
	} else {
		s, err := stockage.OuvrirSQLite(ctx, cfg.Base)
		if err != nil {
			return err
		}
		defer s.Fermer()
		store = s
	}
	if err := initialiserCatalogue(ctx, store); err != nil {
		return err
	}

	svc := rdv.NouveauService(store, nil)
	serveur := &http.Server{
		Addr:    cfg.Adresse,
		Handler: web.NouveauServeur(svc, web.Options{Jeton: cfg.Jeton, Logger: logger}),
		// Sans délais, un client lent peut garder une connexion ouverte indéfiniment.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	rappeleur := &rappels.Rappeleur{
		Store:      store,
		Avance:     2 * time.Hour,
		Intervalle: cfg.IntervalleRappels,
		Logger:     logger,
		// Pas de vrai SMS ici : on journalise. C'est le point à brancher sur un fournisseur.
		Envoyer: func(ctx context.Context, r rdv.RendezVous) error {
			logger.InfoContext(ctx, "rappel", "client", r.Client, "debut", r.Debut)
			return nil
		},
	}
	// Le rappeleur tourne dans sa goroutine ; il s'arrête quand ctx est annulé.
	go rappeleur.Tourner(ctx)

	// ListenAndServe bloque : on le lance dans une goroutine, et on récupère son
	// erreur par un channel.
	erreurServeur := make(chan error, 1)
	go func() {
		logger.Info("démarrage", "adresse", cfg.Adresse, "base", cfg.Base)
		erreurServeur <- serveur.ListenAndServe()
	}()

	select {
	case err := <-erreurServeur:
		// Le serveur n'a pas pu démarrer (port déjà pris, par exemple).
		return err
	case <-ctx.Done():
		logger.Info("arrêt demandé, fin des requêtes en cours")
	}

	// Arrêt propre : on n'accepte plus de connexions, et on laisse 10 s aux
	// requêtes en cours pour se terminer. Le contexte parent est déjà annulé, d'où
	// un contexte neuf.
	ctxArret, annuler := context.WithTimeout(context.Background(), 10*time.Second)
	defer annuler()
	if err := serveur.Shutdown(ctxArret); err != nil {
		return fmt.Errorf("arrêt du serveur : %w", err)
	}
	// Après Shutdown, ListenAndServe renvoie http.ErrServerClosed : c'est normal.
	if err := <-erreurServeur; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	logger.Info("arrêté proprement")
	return nil
}

// initialiserCatalogue crée quelques prestations si le catalogue est vide.
func initialiserCatalogue(ctx context.Context, store storeComplet) error {
	existantes, err := store.Prestations(ctx)
	if err != nil || len(existantes) > 0 {
		return err
	}
	for _, p := range []rdv.Prestation{
		{Nom: "Coupe", DureeMinutes: 30, PrixCentimes: 2500},
		{Nom: "Coupe et brushing", DureeMinutes: 45, PrixCentimes: 3800},
		{Nom: "Couleur", DureeMinutes: 90, PrixCentimes: 6000},
	} {
		if err := store.AjouterPrestation(ctx, &p); err != nil {
			return err
		}
	}
	return nil
}
