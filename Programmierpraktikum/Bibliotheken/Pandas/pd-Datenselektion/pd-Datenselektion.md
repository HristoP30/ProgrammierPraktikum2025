### F1: Welche Probleme könnte der Syntax `dataframe.spaltenname` haben?

Diese Schreibweise ist unflexibler und fehleranfällig:
- Spaltennamen mit Leerzeichen funktionieren nicht (z. B. `dataframe.Gültige Stimmen`).
- Man kann nicht mehrere Spalten gleichzeitig auswählen.
- Heißt eine Spalte wie ein Attribut/eine Methode des DataFrame (z. B. `columns`), kommt es zu Verwechslungen.

Deshalb nutzt man `dataframe["spaltenname"]`.

---

### F2: Enthält `0:n` (auf ein DataFrame angewendet) das Element mit Index `n` oder nur bis `n-1`?

Nur bis `n-1`; das Element mit Index `n` ist nicht enthalten. `erststimmen_df[0:10]` wählt also die Zeilen mit den Indizes 0 bis 9.

---

### F3: Was passiert, wenn man Slicing auf den Spaltenindizes statt den Zeilenindizes versucht?

Das funktioniert nicht für Spalten: `dataframe[start:end]` wählt immer Zeilen aus. Für Spalten nutzt man `dataframe["spaltenname"]` bzw. `dataframe[["spalte1", "spalte2"]]`.

---

### F4: Warum funktioniert `erststimmen_df[["Wahlbezirk", "Gültige Stimmen"]][5]` nicht?

`erststimmen_df["Wahlbezirk"]` gibt eine Series zurück, auf der `[5]` dann eine Zeile anspricht. `erststimmen_df[["Wahlbezirk", "Gültige Stimmen"]]` gibt aber ein DataFrame zurück, und bei einem DataFrame spricht `[]` wieder die Spalten an. `[5]` sucht daher eine Spalte namens `5` statt der Zeile 5.

---

### F5: Welchen Bereich gibt `erststimmen_df.loc[0:3]` zurück?

Die Zeilen mit den Indizes 0, 1, 2 und 3. Bei `loc` ist der Endwert anders als beim normalen Python-Slicing eingeschlossen.

---

### F6: Welchen Bereich gibt `erststimmen_df.loc[:3, "Erststimmen"]` zurück?

Die Werte der Spalte `Erststimmen` für die Zeilen mit den Indizes 0 bis einschließlich 3.

---

### F7: Welchen Bereich gibt `erststimmen_df.loc[:]` zurück?

Das gesamte DataFrame, also alle Zeilen und alle Spalten.

---

### F8: Was tut `erststimmen_df.loc[0:49:10]`?

Es betrachtet die Zeilen von Index 0 bis 49 und wählt davon jede zehnte aus, also die Indizes 0, 10, 20, 30 und 40.

---

### F9: Was bedeutet `erststimmen_df.loc[::10, "Adresse":"Bezirksnummer"]`?

Es wählt jede zehnte Zeile (Indizes 0, 10, 20, ...) aus und gibt davon nur die Spalten von `Adresse` bis einschließlich `Bezirksnummer` zurück.