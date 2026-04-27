## F1: Welche Methoden werden automatisch erzeugt, wenn eine Klasse mit `@dataclass(order=True)` dekoriert wird?

Bei `@dataclass(order=True)` werden automatisch folgende Methoden erzeugt:

* `__lt__()` (less than)
* `__le__()` (less or equal)
* `__gt__()` (greater than)
* `__ge__()` (greater or equal)

---

## F2: Beschreiben Sie einen konkreten Zweck und Fall, für den Sie künftig `dataclass` anstatt `dict` einsetzen werden und warum.

Ich werde `dataclass` statt `dict` einsetzen, wenn ich strukturierte Daten innerhalb meines Programms verarbeite, z. B. für Messwerte einer Wetterstation (Temperatur, Feuchtigkeit, Zeitstempel).

Ich nutze `dataclass` für Messwerte, um die Lesbarkeit durch Punkt-Notation zu erhöhen, eine einfache Sortierung der Datensätze zu ermöglichen und die Datenintegrität mittels frozen=True abzusichern.