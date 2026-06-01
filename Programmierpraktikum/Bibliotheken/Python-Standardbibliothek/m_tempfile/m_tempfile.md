### F1: Beim Namen sollte Ihnen ein deutlicher Unterschied gegenüber benannten Dateien auffallen. Erklären Sie kurz, was dieser Name darstellt.

Statt eines Pfades wird nur eine **Zahl** ausgegeben (z. B. `3`). Das ist der **Filedeskriptor** der Datei, eine vom Betriebssystem vergebene Nummer, über die der Prozess die Datei anspricht. Eine unbenannte temporäre Datei hat **keinen Eintrag im Dateisystem** und damit keinen Pfadnamen, sie ist nur über diesen Deskriptor und nur für den erzeugenden Prozess erreichbar.

---

### F2: Wie erklären Sie sich den ausgegebenen Namen?

Der Name ist zunächst **`None`**. Solange die Daten noch klein genug sind, hält das Spooled Temp File sie nur im **Arbeitsspeicher**. Es gibt also noch gar keine Datei auf der Festplatte und damit auch keinen Namen. Erst wenn die festgelegte Größe (hier 1 kB) überschritten wird, wird der Inhalt in eine echte Datei „ausgerollt" (rollover), und ab dann liefert der Name einen Wert (den Filedeskriptor `3`).