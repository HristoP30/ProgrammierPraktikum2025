### *F1: Betrachten Sie das Ergebnis. Obwohl jedes Element jetzt ein Drittel der Seite Platz hat, sind nur zwei Artikel je Zeile sichtbar. Erklären Sie, warum das so ist.*

Schuld ist das klassische Boxmodell. `width: 33%` gilt nur für den Inhalt eines Artikels.

Dazu kommen aber noch `padding`, `border` und `margin`. Jeder Artikel wird dadurch breiter als 33% der Seite. Drei Artikel passen so nicht mehr in eine Zeile. Sie sehen zwar aus wie ein Drittel, brauchen aber mehr Platz.

Darum stehen nur zwei Artikel nebeneinander. Der dritte rutscht in die nächste Zeile.
