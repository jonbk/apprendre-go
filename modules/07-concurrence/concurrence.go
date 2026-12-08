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
	panic("à faire")
}

// Compteur est sûr en concurrence : plusieurs goroutines peuvent l'incrémenter.
type Compteur struct {
	mu     sync.Mutex
	valeur map[string]int
}

// Incrementer ajoute 1 à la clé.
func (c *Compteur) Incrementer(cle string) {
	panic("à faire")
}

// Valeur lit la clé. La lecture aussi doit être verrouillée : lire pendant
// qu'une autre goroutine écrit dans la map est une course (et un crash possible).
func (c *Compteur) Valeur(cle string) int {
	panic("à faire")
}

// TraiterTous applique f à chaque tâche, avec au plus `ouvriers` goroutines en
// parallèle (un « worker pool »). Les résultats sont dans le même ordre que les
// tâches. Si ctx est annulé, TraiterTous s'arrête au plus vite et renvoie ctx.Err().
func TraiterTous(ctx context.Context, taches []int, ouvriers int, f func(context.Context, int) int) ([]int, error) {
	panic("à faire")
}

// PremierArrive lance toutes les sources en parallèle et renvoie la première réponse.
// Dès qu'une réponse arrive, les autres sources sont annulées par leur contexte.
// Si ctx expire avant toute réponse, renvoie "" et ctx.Err().
func PremierArrive(ctx context.Context, sources ...func(context.Context) string) (string, error) {
	panic("à faire")
}

// Pipeline enchaîne deux étages reliés par des channels :
// generer envoie les entiers de 1 à n, mettreAuCarre les élève au carré.
// La fonction renvoie le channel de sortie : la lecture se fait au fil de l'eau.
func Pipeline(n int) <-chan int {
	panic("à faire")
}
