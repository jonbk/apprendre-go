package stockage

import (
	"context"
	"database/sql"
	_ "embed" // l'import « blanc » active la directive //go:embed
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
	panic("à faire : étape 4")
}

// Fermer libère la base. À appeler avec defer après l'ouverture.
func (s *SQLite) Fermer() error {
	panic("à faire : étape 4")
}

func (s *SQLite) AjouterPrestation(ctx context.Context, p *rdv.Prestation) error {
	panic("à faire : étape 4")
}

func (s *SQLite) Prestations(ctx context.Context) ([]rdv.Prestation, error) {
	panic("à faire : étape 4")
}

func (s *SQLite) Prestation(ctx context.Context, id int64) (rdv.Prestation, error) {
	panic("à faire : étape 4")
}

func (s *SQLite) RendezVousEntre(ctx context.Context, debut, fin time.Time) ([]rdv.RendezVous, error) {
	panic("à faire : étape 4")
}

func (s *SQLite) AjouterRendezVous(ctx context.Context, r *rdv.RendezVous) error {
	panic("à faire : étape 4")
}

func (s *SQLite) SupprimerRendezVous(ctx context.Context, id int64) error {
	panic("à faire : étape 4")
}

func (s *SQLite) MarquerRappelEnvoye(ctx context.Context, id int64) error {
	panic("à faire : étape 4")
}
