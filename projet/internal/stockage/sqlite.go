package stockage

import (
	"context"
	"database/sql"
	_ "embed" // l'import « blanc » active la directive //go:embed
	"errors"
	"fmt"
	"time"

	"github.com/jonbk/apprendre-go/projet/internal/rdv"

	// Le driver s'enregistre auprès de database/sql dans sa fonction init().
	// On l'importe pour cet effet de bord seulement, d'où le « _ ».
	// modernc.org/sqlite est écrit en Go pur : pas besoin de compilateur C (CGO).
	_ "modernc.org/sqlite"
)

// //go:embed intègre le fichier DANS le binaire à la compilation. Le binaire
// reste autonome : pas de fichier SQL à déployer à côté.
//
//go:embed schema.sql
var schema string

// SQLite stocke les données dans un fichier SQLite.
type SQLite struct {
	db *sql.DB
}

var _ rdv.Store = (*SQLite)(nil)

// OuvrirSQLite ouvre (ou crée) la base au chemin donné et applique le schéma.
func OuvrirSQLite(ctx context.Context, chemin string) (*SQLite, error) {
	// Les pragmas passent par l'URL : clés étrangères actives, et 5 s d'attente si
	// la base est verrouillée au lieu d'une erreur immédiate.
	dsn := "file:" + chemin + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	// sql.Open ne se connecte pas encore : il prépare un POOL de connexions.
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("ouverture de %s : %w", chemin, err)
	}
	// SQLite n'accepte qu'un écrivain à la fois : une seule connexion évite les
	// erreurs « database is locked ». C'est un choix de simplicité.
	db.SetMaxOpenConns(1)

	// ExecContext : toutes les requêtes reçoivent le contexte, pour être annulables.
	if _, err := db.ExecContext(ctx, schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("schéma : %w", err)
	}
	return &SQLite{db: db}, nil
}

// Fermer libère la base. À appeler avec defer après l'ouverture.
func (s *SQLite) Fermer() error {
	return s.db.Close()
}

func (s *SQLite) AjouterPrestation(ctx context.Context, p *rdv.Prestation) error {
	// Les « ? » sont des paramètres liés : jamais de concaténation, donc pas
	// d'injection SQL. Comme les requêtes préparées de PDO.
	res, err := s.db.ExecContext(ctx,
		"INSERT INTO prestations (nom, duree_minutes, prix_centimes) VALUES (?, ?, ?)",
		p.Nom, p.DureeMinutes, p.PrixCentimes)
	if err != nil {
		return fmt.Errorf("ajout de la prestation : %w", err)
	}
	p.ID, err = res.LastInsertId()
	return err
}

func (s *SQLite) Prestations(ctx context.Context) ([]rdv.Prestation, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, nom, duree_minutes, prix_centimes FROM prestations ORDER BY id")
	if err != nil {
		return nil, err
	}
	// Indispensable : sans Close, la connexion n'est pas rendue au pool.
	defer rows.Close()

	liste := []rdv.Prestation{}
	for rows.Next() {
		var p rdv.Prestation
		// Scan copie chaque colonne dans la variable pointée, dans l'ordre du SELECT.
		if err := rows.Scan(&p.ID, &p.Nom, &p.DureeMinutes, &p.PrixCentimes); err != nil {
			return nil, err
		}
		liste = append(liste, p)
	}
	// rows.Err() remonte une erreur survenue pendant l'itération.
	return liste, rows.Err()
}

func (s *SQLite) Prestation(ctx context.Context, id int64) (rdv.Prestation, error) {
	var p rdv.Prestation
	err := s.db.QueryRowContext(ctx,
		"SELECT id, nom, duree_minutes, prix_centimes FROM prestations WHERE id = ?", id).
		Scan(&p.ID, &p.Nom, &p.DureeMinutes, &p.PrixCentimes)
	// Aucune ligne : database/sql renvoie sql.ErrNoRows, qu'on traduit en erreur métier.
	if errors.Is(err, sql.ErrNoRows) {
		return rdv.Prestation{}, fmt.Errorf("prestation %d : %w", id, rdv.ErrIntrouvable)
	}
	return p, err
}

func (s *SQLite) RendezVousEntre(ctx context.Context, debut, fin time.Time) ([]rdv.RendezVous, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, client, prestation_id, debut, fin, rappel_envoye
		FROM rendez_vous
		WHERE debut < ? AND ? < fin
		ORDER BY debut`,
		fin.Unix(), debut.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	liste := []rdv.RendezVous{}
	for rows.Next() {
		var r rdv.RendezVous
		var debutUnix, finUnix int64
		if err := rows.Scan(&r.ID, &r.Client, &r.PrestationID, &debutUnix, &finUnix, &r.RappelEnvoye); err != nil {
			return nil, err
		}
		// On relit en UTC : l'instant est le même, seul le fuseau d'affichage diffère.
		r.Debut = time.Unix(debutUnix, 0).UTC()
		r.Fin = time.Unix(finUnix, 0).UTC()
		liste = append(liste, r)
	}
	return liste, rows.Err()
}

func (s *SQLite) AjouterRendezVous(ctx context.Context, r *rdv.RendezVous) error {
	res, err := s.db.ExecContext(ctx,
		"INSERT INTO rendez_vous (client, prestation_id, debut, fin) VALUES (?, ?, ?, ?)",
		r.Client, r.PrestationID, r.Debut.Unix(), r.Fin.Unix())
	if err != nil {
		return fmt.Errorf("ajout du rendez-vous : %w", err)
	}
	r.ID, err = res.LastInsertId()
	return err
}

func (s *SQLite) SupprimerRendezVous(ctx context.Context, id int64) error {
	return s.modifierUn(ctx, id, "DELETE FROM rendez_vous WHERE id = ?")
}

func (s *SQLite) MarquerRappelEnvoye(ctx context.Context, id int64) error {
	return s.modifierUn(ctx, id, "UPDATE rendez_vous SET rappel_envoye = 1 WHERE id = ?")
}

// modifierUn exécute une requête sur un rendez-vous, et emballe ErrIntrouvable
// si aucune ligne n'a été touchée.
func (s *SQLite) modifierUn(ctx context.Context, id int64, requete string) error {
	res, err := s.db.ExecContext(ctx, requete, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("rendez-vous %d : %w", id, rdv.ErrIntrouvable)
	}
	return nil
}
