### F1: Was für Informationen werden in der Spalte "SPD" gespeichert?

In der Spalte SPD steht, wie viele gültige Erststimmen die SPD im jeweiligen Wahlbezirk erhalten hat.

---

### F2: Was ist die höchste Bezirksnummer, die ein Wahlbezirk hat?

Die höchste Bezirksnummer ist 12.

---

### F3: Wie viele Wahlberechtigte gab es für den Wahlbezirk mit der Adresse "01W100"?

Für den Wahlbezirk 01W100 gab es 819 Wahlberechtigte.

---

### F4: Nennen Sie alle verschiedenen Datenwerte, die in der Spalte "Stimmart" vorkommen.

In der Spalte Stimmart kommt nur der Wert Erststimme vor.

---

### F5: Welche Argumente müssen `read_csv()` übergeben werden? (keine optionalen)

Nur das Argument filepath_or_buffer, also der Pfad zur CSV-Datei (bzw. eine Datenquelle). Alle anderen Argumente, auch der Separator sep, sind optional.

```python
erststimmen_datensatz = pd.read_csv("Berlin_BT25_W1.csv", sep=";")
```

---

### F6: Wie viele Zeilen und Spalten hat `erststimmen_datensatz`?

Das Objekt hat 3598 Zeilen und 41 Spalten.

---

### F7: Ist `erststimmen_datensatz` ein DataFrame oder eine Series? Wieso?

Es ist ein DataFrame. Ein DataFrame ist zweidimensional (Zeilen und Spalten), und der Datensatz hat 3598 Zeilen und 41 Spalten. Eine Series wäre dagegen nur eindimensional, also z. B. eine einzelne Spalte.