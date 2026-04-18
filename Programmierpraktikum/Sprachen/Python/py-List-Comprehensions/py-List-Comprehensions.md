## F1: Welche for-Schleifen kann man nicht durch eine gleichwertige List-Comprehension ersetzen? Warum?

- Schleifen mit Seiteneffekten (z. B. `print()`, Datei schreiben)
- Schleifen mit break oder continue
- Sehr komplexe Logik (mehrere Zeilen, try-except)

List-Comprehensions sind nur für das Erstellen einer neuen Liste gedacht und unterstützen keinen komplexen Kontrollfluss.

---

## F2: Welche for-Schleifen könnte man zwar, aber sollte man nicht durch eine gleichwertige List-Comprehension ersetzen? Warum?

- Wenn man nur ein Ergebnis braucht (z. B. Summe) erzeugt unnötige große Liste
- Bei Seiteneffekten (z. B. print()) erzeugt Liste voller None
- Bei Flattening (z. B. Matrix zu einer Liste) schlechte Lesbarkeit

Es verschwendet Speicher, ist ein Anti-Pattern und verletzt die Lesbarkeit. Eine normale for-Schleife ist besser.

--- 

## F3:  Im Artikel wurden "Zen of Python"-Prinzipien erwähnt, anders bekannt auch als "PEP 20". Beschreiben Sie für jedes der folgenden Prinzipien einen Fall, in dem der Einsatz von List-Comprehensions das jeweilige Prinzip verletzt:

### 1. "Flat is better than nested."
Flattening einer Matrix (3x3) mit verschachtelter List-Comprehension.
Die Comprehension wird tief verschachtelt und unübersichtlich, obwohl eine flache for-Schleife einfacher wäre.

### 2. "Readability counts."
Verschachtelte List-Comprehension zum Flattening oder bei komplizierter Logik.
Der Code ist zwar kurz, aber schwer zu lesen und zu verstehen eine normale for-Schleife wäre klarer und besser lesbar.
