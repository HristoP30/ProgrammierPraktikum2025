### F1: Welche Anwendungen von anonymen Strukturen erwähnt der Autor?

Der Autor erwähnt vier Anwendungen von anonymen Strukturen in Golang.
Er verwendet sie für das Marshallen und Unmarshallen von JSON-Daten in HTTP-Handlern.
Er setzt sie ein um einmalige Strukturen zu erstellen die nicht versehentlich woanders wiederverwendet werden können.
Er nutzt sie für Tabellen-getriebene Tests mit Slices von anonymen Strukturen.
Zusätzlich gruppiert er globale Variablen in einer anonymen Struktur.


---

### F2: Wie würden Sie einen Slice mit drei anonymen Strukturen instanziieren, die nur die Felder price, language und author besitzen? Geben Sie den Codeabschnitt in Ihrer Markdown-Datei ab.

```
var books = []struct {
    price    float64
    language string
    author   string
}{
    {price: 29.99, language: "Go", author: "Max Mustermann"},
    {price: 19.99, language: "Python", author: "Jane Doe"},
    {price: 39.99, language: "C++", author: "John Smith"},
}
```

---

### F3: Was fällt Ihnen während der Ausführung auf?

### F3: Was fällt Ihnen während der Ausführung auf?

Alle drei Instanzen der leeren Struktur haben dieselbe Speicheradresse.

---

### F4: Was wäre Ihrer Meinung nach ein guter Grund, eine Struktur per Zeiger statt per Wert zu übergeben? Und was wäre ein weniger überzeugender Grund?

Ein guter Grund, eine Struktur per Zeiger statt per Wert zu übergeben, ist, wenn die Struktur sehr groß ist und man unnötiges Kopieren des gesamten Inhalts vermeiden möchte.

Ein weniger überzeugender Grund wäre, dies nur zu tun, weil man denkt, dass Zeiger generell schneller sind. Außerdem ist die Übergabe per Wert bei primitiven Datentypen wie int, float oder bool in der Regel besser, da diese klein sind, sich günstig kopieren lassen und der Code dadurch einfacher und sicherer bleibt.


---

### F5: Wie würden Sie vorgehen, wenn die Struktur sehr groß ist, aber nicht verändert werden darf?


Wenn die Struktur sehr groß ist, aber nicht verändert werden darf, würde ich einen Zeiger übergeben.
So vermeidet man das Kopieren der gesamten Struktur.

---

### F6: Laut den spezifizierten Alignments, welche dargestellten Speicherzellen dürfen einen bool-Wert adressieren? Welche einen int32-Wert?

Ein bool-Wert darf jede der dargestellten Speicherzellen adressieren. Er hat eine Größe von 1 Byte und ein Alignment von 1. Das bedeutet, er kann an jeder beliebigen Adresse beginnen.

Ein int32-Wert darf nur Speicherzellen adressieren, deren Adresse durch 4 teilbar ist. Er hat eine Größe von 4 Byte und ein Alignment von 4. Deshalb kann er nur an den Adressen 0, 4, 8 oder 12 beginnen.


---

### F7

```
type A struct {
    a bool
    b int32
    c bool
    d int32
}
```

a[0]b[4-7]c[8]d[12-15]


---

### F8

```
type B struct {
    a bool
    b bool
    c int32
    d int32
}
```
a[0]b[1]c[4-7]d[8-11]

---

### F9

```
type C struct {
    a bool
    b int32
    c int32
    d bool
}
```
a[0]b[4-7]c[8-11]d[12]

---

### F10

```
type D struct {
    a int32
    b int32
    c bool
    d bool
}
```
a[0-3]b[4-7]c[8]d[9]


---

### F11: Was ist die minimal erforderliche Größe, um zwei bool- und zwei int32-Felder speichern zu können?

Die minimal erforderliche Größe, um zwei bool-Felder und zwei int32-Felder zu speichern, beträgt 12 Bytes.