### F1: Welche Parameter aus der Series-Dokumentation haben wir bei der Erstellung übergeben? Welchen Effekt hatten sie?

Übergeben wurde nur der Parameter `data` (das Array `buecher_namen_array`):

```python
buecher_namen_series = pd.Series(buecher_namen_array)
```

Effekt: Die Werte des Arrays werden zu den Daten der Series, und es wird automatisch der Standard-Index 0, 1, 2, ... vergeben (da kein `index` angegeben wurde).

---

### F2: Welchen Vorteil kann der benutzerdefinierte Index bei der Erstellung eines DataFrame bieten?

Mit einem benutzerdefinierten Index lassen sich zusammengehörige Daten eindeutig über einen sinnvollen Schlüssel verknüpfen. Hier dient die ISBN als Index, sodass Name, Preis und Bewertung eines Buches direkt über die ISBN gefunden werden. Das ist übersichtlicher und leichter abzufragen als ein automatischer Index (0, 1, 2, ...).

---

### F3: Wie geben Sie mit `spalten_index_wert` und `zeilen_index_wert` ein einzelnes Element aus einem DataFrame zurück (ohne Hilfsvariablen)?

Zuerst die Spalte auswählen (ergibt eine Series), dann über den Zeilenindex das Element:

```python
dataframe[spalten_index_wert][zeilen_index_wert]
```