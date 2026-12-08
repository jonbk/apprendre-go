# 03 · Interfaces et composition (1 h)

## Interfaces implicites

```go
type Forme interface {
    Aire() float64
}
```

Un type qui possède une méthode `Aire() float64` **est** une `Forme`, sans rien déclarer. Aucun `implements`.

Conséquences :
- C'est **celui qui utilise** l'interface qui la définit, pas celui qui l'implémente. Les interfaces sont
  petites (une à trois méthodes) et vivent près du code qui les consomme.
- La bibliothèque standard en est remplie : `io.Reader` (une méthode `Read`), `io.Writer`, `fmt.Stringer`,
  `error` (une méthode `Error() string`), `http.Handler` (une méthode `ServeHTTP`).
- Le proverbe Go : *« accepte des interfaces, renvoie des structs »*.

## Composition plutôt qu'héritage

Il n'y a pas d'`extends`. On **embarque** un type dans un autre, et ses champs et méthodes sont « promus » :

```go
type Horodatage struct{ CreeLe time.Time }
func (h Horodatage) Age() time.Duration { return time.Since(h.CreeLe) }

type Note struct {
    Horodatage        // pas de nom de champ : c'est de l'embedding
    Texte string
}
n.Age()   // fonctionne : la méthode est promue
```

C'est plus proche d'un **trait** PHP que de l'héritage. `Note` n'est pas un `Horodatage`, il en contient un.

## Retrouver le type concret

```go
r, ok := f.(Rectangle)        // assertion de type : ok vaut false si f n'est pas un Rectangle
switch v := x.(type) {        // switch sur le type, l'équivalent d'une suite d'instanceof
case int:    …                // ici, v est un int
case string: …                // ici, v est une string
}
```

## Exercice

Complète `formes.go` : `./dev go test ./modules/03-interfaces/`.

## Pour vérifier que tu as compris

- Ajoute un type `Triangle` dans le test : que faut-il écrire pour qu'il passe dans `AireTotale` ?
- Pourquoi `var _ Forme = Rectangle{}` est-il utile en haut d'un fichier ? Essaie de supprimer une méthode.
