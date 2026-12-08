CREATE TABLE IF NOT EXISTS prestations (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    nom           TEXT    NOT NULL,
    duree_minutes INTEGER NOT NULL CHECK (duree_minutes > 0),
    prix_centimes INTEGER NOT NULL CHECK (prix_centimes >= 0)
);

-- Les instants sont stockés en secondes Unix (UTC) : les comparaisons d'intervalles
-- restent de simples comparaisons d'entiers.
CREATE TABLE IF NOT EXISTS rendez_vous (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    client        TEXT    NOT NULL,
    prestation_id INTEGER NOT NULL REFERENCES prestations (id),
    debut         INTEGER NOT NULL,
    fin           INTEGER NOT NULL,
    rappel_envoye INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS rendez_vous_debut ON rendez_vous (debut);
