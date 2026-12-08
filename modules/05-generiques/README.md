# 05 · Génériques et itérateurs (1 h)

## Génériques

En PHP, les génériques n'existent que dans les annotations PHPStan (`@template T`). En Go, ils sont réels et
vérifiés par le compilateur :

```go
func Filtrer[T any](s []T, garder func(T) bool) []T { … }

pairs := Filtrer([]int{1, 2, 3, 4}, func(n int) bool { return n%2 == 0 })  // T est déduit : int
```

- `[T any]` déclare un paramètre de type. `any` est la contrainte : « n'importe quel type ».
- Une **contrainte** est une interface : `cmp.Ordered` (tout ce qui supporte `<`), `comparable` (tout ce qui
  supporte `==`, condition pour être clé de map).
- Les types peuvent aussi être génériques : `type Pile[T any] struct{ elements []T }`.
- Avec modération : en Go, on préfère du code simple et répété une fois à une abstraction générique de trop.
  Les paquets `slices` et `maps` couvrent déjà l'essentiel.

## Itérateurs (Go 1.23+)

L'équivalent des générateurs PHP (`yield`). Un itérateur est une fonction qui reçoit une fonction `yield` :

```go
func Compter(n int) iter.Seq[int] {
    return func(yield func(int) bool) {
        for i := range n {
            if !yield(i) {   // yield renvoie false si la boucle appelante a fait « break »
                return
            }
        }
    }
}

for i := range Compter(3) { … }   // s'utilise directement dans un for range
```

C'est paresseux, comme un générateur : les valeurs sont produites une à une, à la demande.

## Exercice

Complète `generiques.go` : `./dev go test ./modules/05-generiques/`.
