// Paquet concurrence : goroutines, channels, select, sync et context.
package concurrence

import (
	"context"
	"sync"
)

// SommeParallele découpe nombres en `morceaux` parts, fait la somme de chaque
// part dans sa propre goroutine, puis additionne les sommes partielles reçues
// par un channel.
func SommeParallele(nombres []int, morceaux int) int {
	if morceaux < 1 {
		morceaux = 1
	}
	// Bufferisé à la taille exacte : aucune goroutine ne bloque en envoyant.
	partielles := make(chan int, morceaux)
	taille := (len(nombres) + morceaux - 1) / morceaux // division arrondie au supérieur

	lances := 0
	for debut := 0; debut < len(nombres); debut += taille {
		fin := min(debut+taille, len(nombres)) // min est une fonction intégrée (Go 1.21+)
		part := nombres[debut:fin]
		lances++
		// Chaque goroutine reçoit SA part. Depuis Go 1.22, chaque tour de boucle a
		// ses propres variables, donc capturer part dans la closure est sûr.
		go func() {
			s := 0
			for _, n := range part {
				s += n
			}
			partielles <- s
		}()
	}

	total := 0
	for range lances {
		total += <-partielles
	}
	return total
}

// Compteur est sûr en concurrence : plusieurs goroutines peuvent l'incrémenter.
type Compteur struct {
	mu     sync.Mutex
	valeur map[string]int
}

// Incrementer ajoute 1 à la clé.
func (c *Compteur) Incrementer(cle string) {
	c.mu.Lock()
	// defer garantit le déverrouillage, même si la suite panique.
	defer c.mu.Unlock()
	if c.valeur == nil {
		c.valeur = make(map[string]int)
	}
	c.valeur[cle]++
}

// Valeur lit la clé. La lecture aussi doit être verrouillée : lire pendant
// qu'une autre goroutine écrit dans la map est une course (et un crash possible).
func (c *Compteur) Valeur(cle string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.valeur[cle]
}

// TraiterTous applique f à chaque tâche, avec au plus `ouvriers` goroutines en
// parallèle (un « worker pool »). Les résultats sont dans le même ordre que les
// tâches. Si ctx est annulé, TraiterTous s'arrête au plus vite et renvoie ctx.Err().
func TraiterTous(ctx context.Context, taches []int, ouvriers int, f func(context.Context, int) int) ([]int, error) {
	resultats := make([]int, len(taches))
	// Le channel transporte des indices : chaque ouvrier sait où ranger son résultat.
	// Deux ouvriers n'écrivent jamais au même indice : pas besoin de mutex.
	indices := make(chan int)

	var wg sync.WaitGroup
	for range max(ouvriers, 1) {
		// wg.Go (Go 1.25+) : Add(1), lance la goroutine, puis Done() à la fin.
		wg.Go(func() {
			// range sur un channel : boucle jusqu'à sa fermeture.
			for i := range indices {
				resultats[i] = f(ctx, taches[i])
			}
		})
	}

	// La distribution s'arrête dès que le contexte est annulé.
distribution:
	for i := range taches {
		// Quand deux cas d'un select sont prêts, Go en tire un au hasard : on
		// vérifie d'abord l'annulation pour ne pas distribuer une tâche de trop.
		if ctx.Err() != nil {
			break
		}
		select {
		case indices <- i:
		case <-ctx.Done():
			// Un simple break sortirait seulement du select : l'étiquette permet
			// de sortir de la boucle for.
			break distribution
		}
	}
	close(indices) // les ouvriers sortent de leur range…
	wg.Wait()      // …et on attend qu'ils aient tous fini.

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return resultats, nil
}

// PremierArrive lance toutes les sources en parallèle et renvoie la première réponse.
// Dès qu'une réponse arrive, les autres sources sont annulées par leur contexte.
// Si ctx expire avant toute réponse, renvoie "" et ctx.Err().
func PremierArrive(ctx context.Context, sources ...func(context.Context) string) (string, error) {
	// Un contexte enfant, qu'on annule en partant pour libérer les sources lentes.
	ctx, annuler := context.WithCancel(ctx)
	defer annuler()

	// Bufferisé à len(sources) : les sources perdantes peuvent envoyer leur réponse
	// sans bloquer, donc sans fuite de goroutine.
	reponses := make(chan string, len(sources))
	for _, source := range sources {
		go func() {
			reponses <- source(ctx)
		}()
	}

	select {
	case r := <-reponses:
		return r, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// Pipeline enchaîne deux étages reliés par des channels :
// generer envoie les entiers de 1 à n, mettreAuCarre les élève au carré.
// La fonction renvoie le channel de sortie : la lecture se fait au fil de l'eau.
func Pipeline(n int) <-chan int {
	// <-chan int : un channel en lecture seule, du point de vue de l'appelant.
	generer := func() <-chan int {
		sortie := make(chan int)
		go func() {
			defer close(sortie)
			for i := 1; i <= n; i++ {
				sortie <- i
			}
		}()
		return sortie
	}
	mettreAuCarre := func(entree <-chan int) <-chan int {
		sortie := make(chan int)
		go func() {
			defer close(sortie)
			for v := range entree {
				sortie <- v * v
			}
		}()
		return sortie
	}
	return mettreAuCarre(generer())
}
