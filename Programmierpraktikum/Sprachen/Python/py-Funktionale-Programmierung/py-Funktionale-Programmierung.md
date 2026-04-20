## F1: Nennen und beschreiben Sie kurz die zwei aus Ihrer Sicht wichtigsten Vorteile von funktionaler Programmierung, die im Artikel genannt werden.

- **Modularity:** Funktionale Programmierung zerlegt Probleme in kleine, einfache Funktionen, die leicht zu schreiben, zu lesen und zu korrigieren sind.

- **Ease of debugging and testing:** Kleine reine Funktionen machen Fehler schnell auffindbar (durch Eingabe/Ausgabe-Prüfung) und Tests sehr einfach, ohne komplizierten Systemzustand.

---

## F2: Vergleichen Sie die beiden Lösungen. Welche Variante empfinden Sie als besser lesbar? Stellen Sie sich vor (oder probieren Sie es aus), sie übergeben an die beiden Funktion mehrere Millionen Produkte. Denken Sie, dass die Funktionen sich unterschiedlich verhalten und wenn ja, inwiefern? Wie schätzen Sie die beiden Funktionen hinsichtlich ihrer Laufzeit und Speichernutzung ein und wie lässt sich ggf. dadurch der Unterschied erklären?

Die funktionale Version ist besser lesbar, weil sie klar zeigt, was gemacht wird (Attribute hinzufügen, dann filtern), nicht wie (mit Schleifen und Index-Zugriffen).

Bei mehreren Millionen Produkten:
- Die funktionale Version mit Iteratoren (`map` & `filter`) ist lazy also verbraucht kaum Speicher, solange man nicht `list()` aufruft.
- Die imperative Version mit Listen würde alles sofort im Speicher halten, also deutlich höherer Speicherverbrauch.