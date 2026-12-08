package erreurs

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestTrouver(t *testing.T) {
	u, err := Trouver(1)
	if err != nil || u.Nom != "Ada" {
		t.Fatalf("Trouver(1) = %v, %v", u, err)
	}
	_, err = Trouver(7)
	if !errors.Is(err, ErrIntrouvable) {
		t.Errorf("Trouver(7) : l'erreur doit emballer ErrIntrouvable, reçu %v", err)
	}
	if err != nil && err.Error() != "utilisateur 7 : introuvable" {
		t.Errorf("message = %q", err.Error())
	}
}

func TestValiderEmail(t *testing.T) {
	if err := ValiderEmail("a@b.fr"); err != nil {
		t.Errorf("email valide refusé : %v", err)
	}
	cas := map[string]string{"": "obligatoire", "pas-d-arobase": "format invalide"}
	for email, message := range cas {
		err := ValiderEmail(email)
		var ev *ErrValidation
		// errors.As cherche dans la chaîne une erreur du type de la cible,
		// et la copie dans ev. C'est le « catch (ErrValidation $e) ».
		if !errors.As(err, &ev) {
			t.Errorf("ValiderEmail(%q) = %v, attendu une *ErrValidation", email, err)
			continue
		}
		if ev.Champ != "email" || ev.Message != message {
			t.Errorf("ValiderEmail(%q) = %+v", email, ev)
		}
	}
}

func TestChargerProfil(t *testing.T) {
	if _, err := ChargerProfil(1); err != nil {
		t.Errorf("ChargerProfil(1) : %v", err)
	}

	_, err := ChargerProfil(9)
	if !errors.Is(err, ErrIntrouvable) {
		t.Errorf("ChargerProfil(9) doit emballer ErrIntrouvable : %v", err)
	}
	if err != nil && err.Error() != "profil 9 : utilisateur 9 : introuvable" {
		t.Errorf("message = %q", err.Error())
	}

	_, err = ChargerProfil(2)
	var ev *ErrValidation
	if !errors.As(err, &ev) || ev.Champ != "email" {
		t.Errorf("ChargerProfil(2) doit emballer une *ErrValidation sur email : %v", err)
	}
}

func TestValiderInscription(t *testing.T) {
	if err := ValiderInscription("Ada", "ada@exemple.fr"); err != nil {
		t.Errorf("inscription valide refusée : %v", err)
	}
	err := ValiderInscription("  ", "")
	if err == nil {
		t.Fatal("attendu deux erreurs, reçu nil")
	}
	// Une erreur jointe s'affiche une erreur par ligne.
	lignes := strings.Split(err.Error(), "\n")
	if !slices.Equal(lignes, []string{"nom : obligatoire", "email : obligatoire"}) {
		t.Errorf("erreurs = %q", lignes)
	}
}

func TestExecuter(t *testing.T) {
	err := Executer(func() error {
		var m map[string]int
		m["boum"] = 1 // écrire dans une map nil : panic
		return nil
	})
	if err == nil || !strings.HasPrefix(err.Error(), "panic rattrapé : ") {
		t.Errorf("Executer doit transformer le panic en erreur, reçu %v", err)
	}
	sentinelle := errors.New("normale")
	if err := Executer(func() error { return sentinelle }); err != sentinelle {
		t.Errorf("sans panic, Executer doit renvoyer l'erreur de f telle quelle : %v", err)
	}
}

func TestDefer(t *testing.T) {
	var j Journal
	if err := Traiter(&j, false); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(j.Lignes, []string{"début", "traitement", "fin"}) {
		t.Errorf("succès : %v", j.Lignes)
	}

	j = Journal{}
	if err := Traiter(&j, true); err == nil {
		t.Error("attendu une erreur")
	}
	if !slices.Equal(j.Lignes, []string{"début", "fin"}) {
		t.Errorf("échec : %v", j.Lignes)
	}
}
