### F1: Fassen Sie die fünf Hauptpunkte in eigenen Worten in je einem Satz zusammen.

Snapshots statt Differenzen: Git speichert bei jedem Commit ein vollständiges Abbild aller Dateien (und nur einen Verweis, wenn eine Datei unverändert ist), nicht nur die Änderungen zur Vorversion.

Fast alles läuft lokal: Die meisten Operationen brauchen nur die lokalen Dateien, da die ganze Historie auf der eigenen Festplatte liegt.

Git hat Integrität: Alles wird vor dem Speichern mit einer Prüfsumme (SHA-1-Hash) versehen, sodass keine Änderung oder Beschädigung unbemerkt bleibt.

Git fügt meist nur Daten hinzu: Fast alle Aktionen ergänzen Daten, einmal committete Stände gehen daher kaum verloren.

Die drei Zustände: Dateien sind entweder modified, staged oder committed, passend zu den drei Bereichen Working Tree, Staging Area und Git-Verzeichnis.

---

### F2: Wenn man eine Datei so ändert, dass ihre Größe und ihr Zeitstempel gleich bleiben, woran kann git trotzdem feststellen, dass sie geändert wurde?

An der Prüfsumme. Git berechnet aus dem Inhalt jeder Datei einen SHA-1-Hash. Ändert sich der Inhalt, ändert sich der Hash, auch wenn Größe und Zeitstempel gleich bleiben. So merkt Git die Änderung.

---

### F3: Warum kann man git auch unterwegs oder ohne Internet gut benutzen?

Weil fast alle Operationen nur lokale Dateien brauchen. Die komplette Projekthistorie liegt auf der eigenen Festplatte, man kann also auch offline ansehen, vergleichen und committen und erst später hochladen.

---

### F4: Warum gehen viele Operationen in git so schnell?

Weil Git die Daten lokal liest, statt einen Server zu fragen. Historie ansehen oder Unterschiede berechnen passiert direkt auf der lokalen Datenbank, ohne Netzwerk-Wartezeit, daher wirken die Operationen fast sofortig.

---

### F5: In welchen drei Punkten lässt sich der Git workflow einfach zusammenfassen?

1. Dateien im Working Tree ändern.
2. Genau die gewünschten Änderungen in die Staging Area aufnehmen (stagen).
3. Einen Commit machen, der den Stand aus der Staging Area dauerhaft im Git-Verzeichnis speichert.