### F1: Logischen Ausdruck (`series < value`) auf die Spalte "Die Linke" anwenden, was wird zurückgegeben?

`erststimmen_df["Die Linke"] < 10` liefert eine Series mit booleschen Werten zurück. Für jede Zeile wird geprüft, ob der Wert kleiner als 10 ist: trifft es zu, steht dort True, sonst False.

---

### F2: query() oder Boolean-Indexing, zu welcher Variante neigen Sie und warum?

Ich neige eher zu query(), weil die Bedingungen oft übersichtlicher und leichter lesbar sind, gerade bei mehreren Bedingungen (die SQL-ähnliche Syntax wirkt kompakter). Bei einfachen Filtern ist der Unterschied gering. Ein Nachteil von query() ist, dass die Bedingung als Zeichenkette geschrieben wird, dadurch fallen Fehler manchmal erst zur Laufzeit auf, und nicht alle Datentypen lassen sich gleich gut verwenden.