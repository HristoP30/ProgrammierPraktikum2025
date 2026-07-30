## F1: Welche Teile von 11.4 würde ich zum Protokollieren benutzen?

Ich würde eine **kurze** Fassung nehmen, eine Zeile pro Defekt:

- **11.4.1 Allgemeine Angaben:** nur zwei Felder, wie ich den Defekt gefunden habe (Testlauf, Test, Code lesen) und wie lange die Suche gedauert hat. „Wer hat gemeldet" lasse ich weg, das bin fast immer ich selbst.
- **11.4.2 Symptom:** nur die Liste für die Laufzeit, zum Beispiel „falsche Werte", „läuft endlos", „bricht zu früh ab". Die Listen für Compiler und Linker lasse ich weg. In Python gibt es keinen Linker, und Compilerfehler habe ich noch nie gehabt.
- **11.4.3 Entwurfsfehler:** nur Datenstrukturen und Algorithmen. Die drei Abschnitte zu Schnittstellen-Spezifikationen sind für meine kleinen Programme zu fein.
- **11.4.4 Codierfehler:** nur die Punkte, die es in Python gibt: Initialisierung, falsche Variable, Kontrollfluss, falscher Ausdruck (zum Beispiel off-by-1), fehlende oder überflüssige Operation, Tippfehler, Bibliothek falsch benutzt. Speicher-, Binde- und C-spezifische Punkte lasse ich weg.
- **Zusätzlich:** „Aufgabe falsch verstanden". Das Buch klammert Anforderungsfehler aus. Bei Übungsaufgaben ist das aber eine echte und häufige Ursache.
- **11.4.4.16 (das Tool von der Buch-Webseite)** brauche ich nicht.

---

## F2: Was davon ist vermutlich am nützlichsten? Warum?

**Die Ursache in einem Stichwort** (aus 11.4.3 / 11.4.4)
Das ist der eigentliche Zweck. Nach zwanzig Einträgen sehe ich, welchen Fehler ich am häufigsten mache. Dort kann ich beim nächsten Mal zuerst suchen.

**Die Symptomkategorie** (11.4.2)
Sie kostet fast keine Zeit und hilft beim Schätzen. Metzger schreibt: Anzeigefehler sind meist schnell gefunden, falsche Werte ohne Fehlermeldung dagegen nicht.

Die **Dauer** würde ich auch mitschreiben. Erst dadurch sehe ich, welche Fehlerart mich wirklich Zeit kostet.

---

## F3: Würde ich das bei den mlh-Aufgaben wirklich einsetzen?

Ja, aber nur in der kurzen Form von F1.

Die mlh-Aufgaben sind kleine Python-Programme mit Unterkommandos. Ein langes Formular pro Defekt würde länger dauern als die Fehlersuche selbst. Eine Zeile pro Defekt ist dagegen realistisch.

Kommt es dazu? Nur, wenn es billig bleibt und direkt beim Code liegt, also eine Datei `defekte.csv` im Repo. Was mich abhalten würde: Zeitdruck kurz vor der Abgabe. Dann vergesse ich solche Notizen. Deshalb würde ich die Zeile sofort beim Beheben schreiben, nicht später.

---

## F4: Issue Tracker für die Datensammlung – Stärken, Schwächen, Alternative?

**Stärken**
Er ist schon da, ich muss nichts einrichten. Jeder Defekt bekommt Nummer und Datum. Mit Labels kann ich Symptom und Ursache eintragen. Ich kann den Commit verlinken, der den Defekt behebt, und später nach Labels filtern.

**Schwächen**
Der Tracker ist für den *Ablauf* gemacht: offen oder geschlossen. Genau das kritisiert Metzger in 11.3 das Wichtigste, nämlich das „warum", steht am Ende meist nirgends. Dazu kommt: Für einen Defekt, den ich in fünf Minuten finde, ist ein Issue zu viel Aufwand. Eine echte Statistik gibt es auch nicht, ich kann nur zählen.

**Alternative: eine CSV-Datei im Repo**
Vorteile: eine Zeile pro Defekt, git versioniert sie mit, und ich kann sie später auswerten zum Beispiel mit meinem eigenen `mlh columnpercentage`, das die häufigsten Werte einer Spalte zählt.
Nachteile: Es gibt keine feste Struktur und keine Erinnerung. Ich muss selbst dran denken.

**Zweite Alternative: ein Stichwort in der Commit-Nachricht**, zum Beispiel `ursache: off-by-1`.
Vorteil: keine extra Datei, direkt beim Fix, leicht mit grep zu finden.
Nachteil: geht nur, wenn der Fix ein eigener Commit ist, und ist später kaum zu korrigieren.

---

## F5: Wann wären 11.5 oder 11.6 sinnvoll? Erwarte ich solche Umstände?

**11.5 Ursache-Ereignis-Diagramm:** sinnvoll, wenn ein Versagen aus einer *Kette* von Ereignissen entsteht und mehrere Bedingungen zusammenkommen. Also zum Beispiel bei einem Post Mortem, das andere später lesen sollen.

**11.6 Fehlerbaum:** Das Buch sagt selbst, dass er für ein einzelnes Programm mit einem Benutzer zu viel ist. Er ist für mehrere Prozesse, Rechner oder Clients gedacht.

**Erwarte ich das?** Im ProPra eher nicht. Die mlh-Programme sind Einzelprozesse mit einem Benutzer. Am nächsten käme `linkcheck` mit Netzwerk und asynchronen Anfragen: dort spielen Timeouts und fremde Server mit. Bei einer echten Client-Server-Anwendung später halte ich beide Verfahren für sinnvoll.
