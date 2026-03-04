F1:  Benutzen Sie den Abschnitt "Two Categories of Go Types" im Artikel go101: Value Parts um die Frage zu beantworten, was Einblocktypen und Mehrblocktypen sind.

- Einblocktypen sind Go-Typen, deren Werte vollständig in einem einzigen zusammenhängenden Speicherblock liegen.

- Mehrblocktypen sind Typen, deren Werte aus einem direkten Teil bestehen, der auf weitere indirekte Teile in anderen Speicherblöcken verweist.


F2: Wie wird ein `int`-Array der Länge 5 deklariert?

Ein int-Array der Länge 5 wird deklariert mit: `var a [5]int`




F3: Wie wird ein `int`-Array der Länge 5 definiert (also mit Werten befüllt)?

Ein int-Array der Länge 5 wird definiert mit: `a := [5]int{1, 2, 3, 4, 5}`





F4: Wie greift man per Index auf ein bestimmtes Element eines Arrays zu?

Man greift per Index zu mit eckigen Klammern, z. B. a[0] oder a[3] = 10
Der Index beginnt bei 0, also ist a[0] das erste Element.





F5: Kann man in einer Variable vom Typ `[5]int` ein Array wie `{7, 8, 9, 10}` speichern? Begründen Sie Ihre Antwort.

Ja, man kann `{7, 8, 9, 10}` in eine Variable vom Typ `[5]int` schreiben.
Go füllt dann das fehlende letzte Element automatisch mit `0` auf, also ergibt sich `{7, 8, 9, 10, 0}`



F6: Was ist der Nullwert eines Arrays?

Der Nullwert eines Arrays ist ein Array, dessen alle Elemente den Nullwert ihres Elementtyps haben (bei int &rarr; 0).



F7: Was passiert, wenn man ein bestehendes Array einer anderen Variable zuweist? Entstehen dadurch zwei eigenständige Arrays oder eine gemeinsame Referenz?

Da Arrays in Go Einblocktypen sind, wird bei einer Zuweisung der gesamte (einzige) Speicherblock vollständig kopiert. Es entstehen daher zwei eigenständige Arrays.



F8: Was passiert mit dem Array `evenNumbers`, wenn Sie ein Element in `evenNumbersSlice` auf `42` setzen?

Wenn Sie ein Element in `evenNumbersSlice` auf `42` setzen, ändert sich auch das entsprechende Element im ursprünglichen Array `evenNumbers`, weil der Slice auf denselben zugrunde liegenden Speicherbereich zeigt.


