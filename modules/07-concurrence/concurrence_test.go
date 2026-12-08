package concurrence

import (
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSommeParallele(t *testing.T) {
	nombres := make([]int, 1000)
	for i := range nombres {
		nombres[i] = i + 1
	}
	for _, morceaux := range []int{1, 3, 7, 1000, 5000} {
		if got := SommeParallele(nombres, morceaux); got != 500500 {
			t.Errorf("SommeParallele(1..1000, %d) = %d, attendu 500500", morceaux, got)
		}
	}
	if got := SommeParallele(nil, 4); got != 0 {
		t.Errorf("SommeParallele(nil) = %d", got)
	}
}

func TestCompteur(t *testing.T) {
	var c Compteur
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			for range 100 {
				c.Incrementer("visites")
			}
		})
	}
	wg.Wait()
	if got := c.Valeur("visites"); got != 10000 {
		t.Errorf("Valeur = %d, attendu 10000 (lance aussi go test -race)", got)
	}
}

func TestTraiterTous(t *testing.T) {
	var enCours, maxEnCours atomic.Int32
	f := func(_ context.Context, n int) int {
		courant := enCours.Add(1)
		// On retient le pic de parallélisme observé.
		for {
			m := maxEnCours.Load()
			if courant <= m || maxEnCours.CompareAndSwap(m, courant) {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
		enCours.Add(-1)
		return n * 10
	}

	taches := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	got, err := TraiterTous(context.Background(), taches, 3, f)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}) {
		t.Errorf("résultats = %v (l'ordre doit être conservé)", got)
	}
	if m := maxEnCours.Load(); m > 3 || m < 2 {
		t.Errorf("parallélisme maximal observé = %d, attendu entre 2 et 3", m)
	}
}

func TestTraiterTousAnnule(t *testing.T) {
	ctx, annuler := context.WithCancel(context.Background())
	var traitees atomic.Int32
	f := func(_ context.Context, n int) int {
		if traitees.Add(1) == 2 {
			annuler()
		}
		return n
	}
	_, err := TraiterTous(ctx, make([]int, 1000), 1, f)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, attendu context.Canceled", err)
	}
	if n := traitees.Load(); n > 10 {
		t.Errorf("%d tâches traitées après annulation : il faut s'arrêter plus tôt", n)
	}
}

func TestPremierArrive(t *testing.T) {
	lente := func(ctx context.Context) string {
		select {
		case <-time.After(time.Second):
			return "lente"
		case <-ctx.Done():
			return "annulée"
		}
	}
	rapide := func(context.Context) string { return "rapide" }

	debut := time.Now()
	got, err := PremierArrive(context.Background(), lente, rapide, lente)
	if err != nil || got != "rapide" {
		t.Errorf("PremierArrive = %q, %v", got, err)
	}
	if time.Since(debut) > 500*time.Millisecond {
		t.Error("PremierArrive a attendu les sources lentes")
	}

	ctx, annuler := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer annuler()
	bloquee := func(context.Context) string { time.Sleep(200 * time.Millisecond); return "trop tard" }
	if _, err := PremierArrive(ctx, bloquee); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, attendu context.DeadlineExceeded", err)
	}
}

func TestPipeline(t *testing.T) {
	var got []int
	for v := range Pipeline(5) {
		got = append(got, v)
	}
	if !slices.Equal(got, []int{1, 4, 9, 16, 25}) {
		t.Errorf("Pipeline(5) = %v", got)
	}
}
