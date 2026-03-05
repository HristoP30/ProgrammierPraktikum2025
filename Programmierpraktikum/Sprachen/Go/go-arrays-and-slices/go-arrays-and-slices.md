### F1:  Benutzen Sie den Abschnitt "Two Categories of Go Types" im Artikel go101: Value Parts um die Frage zu beantworten, was Einblocktypen und Mehrblocktypen sind.

- **Einblocktypen** sind Go-Typen, deren Werte vollständig in einem einzigen zusammenhängenden Speicherblock liegen.
- **Mehrblocktypen** sind Typen, deren Werte aus einem direkten Teil bestehen, der auf weitere indirekte Teile in anderen Speicherblöcken verweist.

---

### F2: Wie wird ein `int`-Array der Länge 5 deklariert?

Ein int-Array der Länge 5 wird deklariert mit:
```go
var a [5]int
```

---

### F3: Wie wird ein `int`-Array der Länge 5 definiert (also mit Werten befüllt)?

Ein int-Array der Länge 5 wird definiert mit:
```go
a := [5]int{1, 2, 3, 4, 5}
```

---

### F4: Wie greift man per Index auf ein bestimmtes Element eines Arrays zu?

Man greift mit eckigen Klammern auf ein Element zu. Der Index beginnt bei `0`.

```go
a[0]       // erstes Element lesen
a[3] = 10  // viertes Element setzen
```

---

### F5: Kann man in einer Variable vom Typ `[5]int` ein Array wie `{7, 8, 9, 10}` speichern? Begründen Sie Ihre Antwort.

Ja, Go füllt das fehlende letzte Element automatisch mit dem Nullwert `0` auf, sodass sich ergibt:

```go
[5]int{7, 8, 9, 10, 0}
```

---


### F6: Was ist der Nullwert eines Arrays?

Der Nullwert eines Arrays ist ein Array, bei dem alle Elemente den Nullwert ihres Elementtyps haben. Bei `[5]int` also:

```go
[5]int{0, 0, 0, 0, 0}
```

--- 

### F7: Was passiert, wenn man ein bestehendes Array einer anderen Variable zuweist? Entstehen dadurch zwei eigenständige Arrays oder eine gemeinsame Referenz?

Da Arrays in Go **Einblocktypen** sind, wird der gesamte Speicherblock bei einer Zuweisung **vollständig kopiert**. Es entstehen zwei völlig eigenständige Arrays

---

### F8: Was passiert mit dem Array `evenNumbers`, wenn Sie ein Element in `evenNumbersSlice` auf `42` setzen?

Wenn Sie ein Element in `evenNumbersSlice` auf `42` setzen, ändert sich auch das entsprechende Element im ursprünglichen Array `evenNumbers`, weil der Slice auf denselben zugrunde liegenden Speicherbereich zeigt.

---

### F9: Ändern Sie die Zeile 14 im A-Tour-Of-Go-Beispiel zu `s = s[:14]`

Die ursprüngliche Kapazität des Slice beträgt nur `6`. Das Setzen der Länge auf `14` überschreitet diese Kapazität und führt zu einem **Runtime Panic**:

```
runtime error: slice bounds out of range [:14] with capacity 6
```

--- 

### F10: Was ist die Kapazität des Slice `s`?

```go
arr := [5]int{7, 8, 9, 13, 14}
s := arr[2:]
```

**Kapazität von `s`: 3**

`s` beginnt bei Index 2. Vom Startindex bis zum Ende des Arrays (`arr[2]`, `arr[3]`, `arr[4]`) sind es 3 Elemente.

--- 

### F11: Was ist die Kapazität des Slice `s`? Was ist seine Länge?

```go
arr := [10]int{0, 4, 5, 3, 2, 7, 8, 9, 13, 14}
s := arr[2:6]
```


**Länge von `s`: 4** – `arr[2:6]` nimmt die Indizes 2, 3, 4, 5, also 4 Elemente.

**Kapazität von `s`: 8** – vom Startindex 2 bis zum Ende des Arrays (Index 9).

--- 

### F12: Was ist die Kapazität des Slice `s2`? Was ist seine Länge?

```go
arr := [10]int{0, 4, 5, 3, 2, 7, 8, 9, 13, 14}
s := arr[2:6]
s2 := s[:0]
```

**Länge von `s2`: 0** – `s[:0]` setzt die Länge auf 0.

**Kapazität von `s2`: 8** – die Kapazität von `s` (8) bleibt vollständig erhalten.

---

### F13: Was geben die zwei `fmt.Println()`-Anweisungen jeweils aus?

```go
arr := [5]int{7, 9, 11, 13, 14}
sl := arr[0:2:2]
sl[0] = 42
sl = append(sl, 8)
fmt.Println(sl)   // (1)
fmt.Println(arr)  // (2)
```

`fmt.Println(sl)` gibt aus: `[42 8]`

`fmt.Println(arr)` gibt aus: `[42 9 11 13 14]`

**Erklärung:**

`sl[0] = 42` ändert auch `arr[0]`, weil beide denselben zugrundeliegenden Array nutzen. Beim `append(sl, 8)` ist die Kapazität von `sl` bereits voll, deshalb entsteht ein neuer zugrundeliegender Array und das ursprüngliche `arr` bleibt bis auf das erste Element unverändert



### F14: Was befindet sich am Ende in Variablen `arr`, `sl1` und `sl2`? Was ist das zugrundeliegende Array von `sl1` und `sl2`?

```go
arr := [6]int{10, 20, 30, 40, 50, 60}
sl1 := arr[1:4]
sl2 := sl1[:cap(sl1)]
sl2[3] = 99
```

`arr` enthält am Ende: `[10 20 30 40 99 60]`

`sl1` enthält am Ende: `[20 30 40]`

`sl2` enthält am Ende: `[20 30 40 99]`

Beide Slices `sl1` und `sl2` haben dasselbe zugrundeliegende Array, nämlich das ursprüngliche Array `arr`.

**Erklärung:**
- `sl1 := arr[1:4]` zeigt auf die Indizes 1–3 von `arr`, mit einer Kapazität von 5.
- `sl2 := sl1[:cap(sl1)]` erweitert den Slice auf die volle Kapazität, also auf die Indizes 1–5.
- `sl2[3] = 99` setzt `arr[4]` auf `99`, was in allen drei Variablen sichtbar ist, da sie denselben Speicher teilen.

