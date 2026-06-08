### F1: Was machen die Methoden `head(n)` und `tail(n)`?

`head(n)` gibt die ersten n Zeilen eines DataFrame zurück, `tail(n)` die letzten n Zeilen. Beide dienen dazu, sich schnell einen Überblick zu verschaffen, ohne das ganze DataFrame auszugeben.

---

### F2: Was würde `example_df.tail(-3)` zurückgeben?

Alle Zeilen außer den ersten drei.

---

### F3: Was passiert bei `example_df.head(n)`, wenn n größer ist als die Anzahl der Zeilen?

Es werden einfach alle Zeilen zurückgegeben, ohne Fehler.

---

### F4: Welcher Wahlbezirk kommt bei `random_state=42` und `n=1` heraus? (Adresse)

Der Wahlbezirk mit der Adresse 03W823. `random_state` legt den Startwert des Zufallsgenerators fest, dadurch ist die Auswahl reproduzierbar (bei jedem Lauf dasselbe Ergebnis).

---

### F5: Wieso liefert `sample()` eventuell informativere Einblicke als `head()` und `tail()`?

`sample()` wählt zufällige Einträge aus dem ganzen Datensatz und zeigt so eher die Bandbreite und Besonderheiten der Werte. `head()` und `tail()` zeigen nur Anfang bzw. Ende, die nicht repräsentativ sein müssen.

---

### F6: Wie viele Spalten hat `erststimmen_df`?

41 Spalten (ablesbar aus `erststimmen_df.info()`).

---

### F7: Wie viele Spalten speichern Integer-Daten?

33 Spalten mit dem Datentyp int64 (laut der dtypes-Zeile in `info()`).

---

### F8: Was ist der Rückgabewert von `info()`?

`None`. Die Methode gibt die Infos direkt auf der Konsole aus und liefert keinen Wert zurück.

---

### F9: Welche Spalte hat die wenigsten Einträge?

Die Spalte `aufn` mit 0 non-null Einträgen, während alle anderen 3598 non-null Einträge haben.

---

### F10: In welchem Attribut werden die Zeileneinträge gespeichert?

Im Attribut `index`. Zugriff über `erststimmen_df.index`.

---

### F11: Zu welcher Art von Spalten führt `describe()` Daten auf, und wieso nicht zu den anderen?

Standardmäßig nur zu numerischen Spalten (z. B. int64, float64), da nur dort Kennzahlen wie Mittelwert, Standardabweichung, Minimum, Maximum und Quartile sinnvoll sind. Für Text-Spalten (str) sind solche Werte nicht sinnvoll, daher werden sie weggelassen.

---

### F12: Maximale Anzahl an Stimmen für die SPD in einem Wahlbezirk?

318 (`erststimmen_df.describe()["SPD"]["max"]`).

---

### F13: Minimale Anzahl an Stimmen für die CDU in einem Wahlbezirk?

8 (`erststimmen_df.describe()["CDU"]["min"]`).

---

### F14: Durchschnittliche Stimmenzahl der FDP?

Etwa 14,61 Stimmen pro Wahlbezirk (`erststimmen_df.describe()["FDP"]["mean"]`).