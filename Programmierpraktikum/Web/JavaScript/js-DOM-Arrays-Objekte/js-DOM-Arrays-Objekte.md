### *F1: Warum ist es sinnvoll, zuerst die Daten im Array zu ändern und nicht direkt das DOM zu manipulieren?*

Das Array ist die eigentliche Datenquelle. Die Anzeige im HTML wird erst danach aus diesen Daten erzeugt. So passen Daten und Anzeige immer zusammen.

Ändert man nur das DOM, steht die Änderung nicht im Array. Man sieht sie zwar, aber gespeichert ist sie nicht. Beim nächsten Neuzeichnen der Liste ist sie wieder weg.

Der Code wird außerdem übersichtlicher und leichter zu pflegen. Alle Informationen stehen an einer Stelle im Array. Die Anzeige kann man jederzeit mit einem neuen Aufruf von `renderListe()` aktualisieren.

---

### *F2: Angenommen, Sie möchten statt einer Produktliste eine Liste von Blogbeiträgen anzeigen (z. B. mit titel und autor). Welche Teile Ihres Programms müssten angepasst werden und welche könnten unverändert bleiben?*

Ändern müsste man vor allem das Array mit den Daten. Statt Produkten mit `name` und `preis` hätte man Blogbeiträge mit `titel` und `autor`. Auch die Ausgabe in der Render-Funktion müsste man anpassen. Sie soll dann Titel und Autor anzeigen und keinen Preis.

Die Grundidee bleibt gleich. Die Daten stehen in einem Array. Eine Funktion zeichnet die Liste neu. Die DOM-Elemente entstehen weiter mit `createElement()` und `appendChild()`. Auch die Trennung von Daten und Darstellung bleibt so, wie sie ist.