### F1: Wird hier wirklich ein bestehender Commit modifiziert? Wenn nein, was passiert stattdessen?

Nein. Der alte Commit wird nicht verändert, sondern komplett durch einen neuen Commit (mit neuem Hash) ersetzt, der seinen Platz einnimmt. Es ist also so, als hätte der vorherige Commit nie existiert: Er wird aus der Historie verdrängt und der neue Commit steht an seiner Stelle.

---

### F2: Wir setzen mit unseren Befehlen die Datei im Arbeitsverzeichnis auf einen vorherigen Zustand zurück. Was passiert dabei mit dem zweiten Commit?

Der zweite Commit bleibt erhalten und wird nicht gelöscht. `git restore` mit Angabe des ersten Commits ändert nur den Inhalt der Datei im Arbeitsverzeichnis zurück, der Commit selbst bleibt in der Historie bestehen. Danach hat man also eine geänderte (nicht committete) Datei, deren Inhalt wieder dem ersten Commit entspricht, während der zweite Commit weiterhin im Log steht.