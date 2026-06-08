### F1: Können Sie `max()` auf eine Spalte mittels `apply()` anwenden, um das Maximum der Spalte zu bestimmen? Begründen Sie.

Nein. `apply()` wendet eine Funktion auf jeden einzelnen Eintrag einer Series an. `max()` braucht aber die ganze Spalte, um das größte Element zu finden.

`apply(max)` würde also nicht das Maximum der ganzen Spalte berechnen, sondern die Funktion nur auf die einzelnen Werte anwenden.

---

### F2: Wenden Sie `max()` mittels `apply()` auf das ganze erststimmen_df an. Was passiert, wenn Sie `apply()` auf ein DataFrame statt auf eine Series anwenden? Beschreiben Sie die Rückgabe.

Wird `apply()` auf ein DataFrame angewendet, arbeitet die Funktion standardmäßig auf den einzelnen Spalten.

Bei `apply(max)` wird für jede Spalte ihr Maximum bestimmt. Die Rückgabe ist eine Series, deren Index die Spaltennamen sind und deren Werte die jeweiligen Maxima der Spalten.

---

### F3: Was berechnet `max()` im folgenden Beispiel? Wie ist `x` in dem Fall aufgebaut?

```python
max_series = erststimmen_df[["SPD","CDU","AfD"]].apply(lambda x: max(x), axis=1)
```

Durch `axis=1` wird die Funktion auf jede Zeile angewendet. `x` ist dabei jeweils eine Series mit den Werten der Spalten "SPD", "CDU" und "AfD" einer einzelnen Zeile.

`max(x)` berechnet den größten dieser drei Werte. Die Rückgabe ist eine Series, die für jede Zeile die höchste Stimmenzahl von SPD, CDU oder AfD enthält.

---

### F4: Erklären Sie den Unterschied zwischen `map()` und `apply()` in Bezug auf ihre typische Verwendung. Wann ist `map()` ausreichend, wann braucht man `apply()`?

`map()` nimmt man typischerweise für einfache Zuordnungen, zum Beispiel wenn Werte mit einem Dictionary oder einer einfachen Funktion ersetzt werden sollen. Dabei wird jeder Wert einer Series unabhängig von den anderen verarbeitet.

`apply()` ist allgemeiner und flexibler. Es kann beliebige Funktionen auf die Elemente einer Series oder auf ganze Zeilen bzw. Spalten eines DataFrames anwenden und eignet sich daher auch für komplexere Berechnungen.

`map()` reicht, wenn einzelne Werte nur umgewandelt oder ersetzt werden sollen. `apply()` braucht man, wenn die Verarbeitung komplexer ist oder auf ganze Zeilen bzw. Spalten angewendet werden soll.