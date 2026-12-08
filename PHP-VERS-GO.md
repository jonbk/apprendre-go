# Antisèche PHP → Go

## Variables et types

| PHP | Go | Remarque |
|---|---|---|
| `$x = 3;` | `x := 3` | `:=` déclare et infère le type. Seulement dans une fonction. |
| `int $x = 0;` | `var x int` | Toute variable vaut sa **valeur zéro** : `0`, `""`, `false`, `nil`. Jamais « non définie ». |
| `const TAUX = 0.2;` | `const taux = 0.2` | |
| `?string` | `*string`, ou `string` + un booléen | Pas de type nullable : on utilise un pointeur ou la forme `valeur, ok`. |
| `mixed` | `any` | À éviter : on perd le typage. |
| `(int) "42"` | `strconv.Atoi("42")` | Aucune conversion implicite, même `int` vers `int64`. |
| `"Bonjour $nom"` | `fmt.Sprintf("Bonjour %s", nom)` | `%v` affiche n'importe quoi, `%+v` ajoute les noms des champs. |
| `strlen($s)` | `len(s)` | Nombre d'**octets**. Pour les caractères : `utf8.RuneCountInString(s)`. |

## Tableaux

PHP n'a qu'un type, `array`. Go en a deux :

| PHP | Go |
|---|---|
| `$l = [1, 2, 3];` (liste) | `l := []int{1, 2, 3}` : un **slice** |
| `$l[] = 4;` | `l = append(l, 4)` : on réaffecte toujours le résultat |
| `count($l)` | `len(l)` |
| `$m = ['a' => 1];` (dictionnaire) | `m := map[string]int{"a": 1}` : une **map** |
| `isset($m['a'])` | `v, ok := m["a"]` |
| `unset($m['a'])` | `delete(m, "a")` |
| `foreach ($l as $i => $v)` | `for i, v := range l` |
| `array_map`, `array_filter` | une boucle `for`, ou `slices.*` et `maps.*` |
| `in_array($x, $l)` | `slices.Contains(l, x)` |
| `sort($l)` | `slices.Sort(l)` |

⚠️ L'ordre de parcours d'une map est **aléatoire**, contrairement aux tableaux PHP.

## Contrôle

| PHP | Go |
|---|---|
| `for`, `while`, `foreach` | uniquement `for` : `for i := 0; i < n; i++`, `for cond {}`, `for {}`, `for range n` |
| `if ($x) { }` | `if x { }` : pas de parenthèses, accolades obligatoires |
| `switch` avec `break` | `switch` sans `break` : un `case` ne déborde pas sur le suivant |
| `match` | `switch` sans expression : `switch { case x > 3: … }` |
| `$a ?: $b`, `$a ?? $b` | pas d'opérateur ternaire : écris un `if` |

## Fonctions

| PHP | Go |
|---|---|
| `function f(int $a): int` | `func f(a int) int` |
| `return [$a, $b];` | `return a, b` : plusieurs valeurs de retour, natif |
| `fn($x) => $x * 2` | `func(x int) int { return x * 2 }` |
| `use ($y)` | rien à faire : les closures capturent automatiquement |
| arguments nommés | rien de tel : on passe une struct d'options |
| `...$args` | `args ...int`, et `f(l...)` pour étaler un slice |

## Objets

| PHP | Go |
|---|---|
| `class` | `type X struct { … }` + des méthodes |
| `__construct` | une fonction `NewX(…) *X` (ou `NouveauX`) par convention |
| `public` / `private` | **Majuscule** = exporté hors du paquet, minuscule = privé au paquet |
| `$this` | le **receveur** : `func (c *Compte) Deposer(…)` |
| `extends` | n'existe pas : on compose par **embedding** |
| `implements I` | rien à déclarer : un type satisfait une interface s'il en a les méthodes |
| `instanceof` | `v, ok := x.(Type)` ou `switch v := x.(type)` |
| `static` | des fonctions et variables de paquet |
| `__toString` | la méthode `String() string` (interface `fmt.Stringer`) |

Les objets PHP sont toujours passés par référence (en réalité par handle). En Go, **tout est copié**, struct
comprise. Pour modifier l'original, il faut passer un pointeur.

## Erreurs

| PHP | Go |
|---|---|
| `throw new NotFound()` | `return nil, ErrIntrouvable` |
| `try { } catch (NotFound $e)` | `if errors.Is(err, ErrIntrouvable) { }` |
| `catch (ValidationException $e)` puis `$e->field` | `var ev *ErrValidation; if errors.As(err, &ev) { ev.Champ }` |
| `throw new X('…', previous: $e)` | `fmt.Errorf("contexte : %w", err)` |
| `finally` | `defer` |
| erreur fatale | `panic`, réservé aux bugs, jamais au flux normal |

## Outillage

| PHP | Go |
|---|---|
| `composer.json` | `go.mod` |
| `composer require x/y` | `go get x/y` |
| `composer install` | `go mod download` (ou rien : le build télécharge) |
| PHP-CS-Fixer | `gofmt` (un seul style, non négociable) |
| PHPStan | `go vet`, et le compilateur fait le reste |
| PHPUnit | `go test`, intégré |
| Xdebug et profiling | `go test -bench`, `pprof` |
| `php -S localhost:8000` | `go run .` |
| PHP-FPM + Nginx | un binaire qui écoute lui-même sur un port |
