### F1: Nennen Sie durchnummeriert 6 bis 8 Detailregeln, die Sie bislang nicht (oder nicht konsequent) befolgen, aber wertvoll finden und sich künftig angewöhnen wollen. Mit "nennen" ist gemeint, die Regel ausformuliert wiederzugeben, ob als wörtliches Zitat oder in eigenen Worten. Ungefähre Bezeichnungen reichen nicht. Ganze Themenkreise oder Gruppen von Regeln kommen also nicht in Frage.

---

**1. Kein Ausrichten von Zuweisungsoperatoren mit mehreren Leerzeichen**

Leerzeichen um einen Operator herum dienen nur der Lesbarkeit des einzelnen Ausdrucks
nicht dem optischen Ausrichten mehrerer Zeilen untereinander.

```python
# Richtig:
x = 1
y = 2
long_variable = 3

# Falsch:
x             = 1
y             = 2
long_variable = 3
```

---

**2. Leerzeichen bei Operatoren unterschiedlicher Priorität gezielt einsetzen**

Bei Ausdrücken mit Operatoren verschiedener Priorität sollte man Leerzeichen
um die Operatoren *niedrigster* Priorität weglassen, um die Bindung zu verdeutlichen.
Dabei gilt: nie mehr als ein Leerzeichen, und immer symmetrisch.

```python
# Richtig:
i = i + 1
x = x*2 - 1
hypot2 = x*x + y*y
c = (a+b) * (a-b)

# Falsch:
x = x * 2 - 1        # * hat höhere Priorität, gehört enger ans Operand
c = (a + b) * (a - b)
```

*Ich habe bisher immer Leerzeichen um `*` gesetzt.*

---

**3. Keine zusammengesetzten Anweisungen in einer Zeile**

Mehrere Anweisungen in einer Zeile (durch `;` getrennt oder nach einem `if`) sind
grundsätzlich zu vermeiden.

```python
# Richtig:
if foo == 'blah':
    do_blah_thing()
do_one()
do_two()
do_three()

# Falsch:
if foo == 'blah': do_blah_thing()
do_one(); do_two(); do_three()
```

---

**4. Inline-Kommentare nur verwenden, wenn sie echten Mehrwert bieten**

Kommentare, die lediglich wiederholen, was der Code offensichtlich tut, sind
überflüssig und ablenkend. Nur dann kommentieren, wenn der *Grund* für eine
Anweisung nicht selbsterklärend ist.

```python
# Überflüssig:
x = x + 1                 # x um 1 erhöhen

# Sinnvoll:
x = x + 1                 # Randbereich ausgleichen
```

---

**5. Konstanten in GROSSBUCHSTABEN mit Unterstrichen schreiben**

Konstanten werden auf Modulebene definiert und vollständig in Großbuchstaben
geschrieben, Wörter durch Unterstriche getrennt.

```python
MAX_OVERFLOW = 128
TOTAL = 0
```

---

**6. Zeilenumbruch vor (nicht nach) einem binären Operator**

Jahrzehntelang war der Umbruch *nach* dem Operator üblich  heute empfiehlt
PEP 8 den Umbruch *vor* dem Operator (nach dem Vorbild mathematischer Notation
von Donald Knuth). So bleibt der Operator nah am rechten Operanden und die
Ausrichtung ist leichter zu lesen.

```python
# Falsch: Operatoren stehen weit weg von ihren Operanden:
income = (gross_wages +
          taxable_interest +
          (dividends - qualified_dividends) -
          ira_deduction -
          student_loan_interest)

# Richtig: Operatoren stehen am Anfang der Folgezeile:
income = (gross_wages
          + taxable_interest
          + (dividends - qualified_dividends)
          - ira_deduction
          - student_loan_interest)
```

---

**7. Context Manager nur dann ohne explizite Methode verwenden, wenn er ausschließlich eine Ressource öffnet und schließt**

Tut ein Context Manager mehr als das bloße Freigeben einer Ressource, soll er
über eine benannte Methode aufgerufen werden, damit die Absicht klar ist.

```python
# Richtig: die Methode macht deutlich, was passiert:
with conn.begin_transaction():
    do_stuff_in_transaction(conn)

# Falsch: unklar, ob __enter__/__exit__ nur die Verbindung schließen
# oder auch eine Transaktion verwalten:
with conn:
    do_stuff_in_transaction(conn)
```

---

**8. Vergleiche mit `None` immer mit `is` oder `is not` durchführen, nie mit `==`**

`None` ist ein Singleton. Der Vergleich mit `==` testet Gleichheit (Wert),
`is` testet Identität und das ist bei `None`-Prüfungen stets das Gemeinte.

```python
# Richtig:
if result is None:
    ...
if result is not None:
    ...

# Falsch:
if result == None:
    ...
if result != None:
    ...
```

---

### F2: Nennen Sie durchnummeriert 2 bis 4 Detailregeln, die Sie nicht (oder nicht in der gegebenen Form) sinnvoll finden. Begründen Sie. Soweit im Standard diese Regeln eine Begründung haben, muss ihre Begründung darauf Bezug nehmen.

**1. Leerzeichen bei Operatoren unterschiedlicher Priorität**

PEP 8 empfiehlt, bei Ausdrücken mit Operatoren verschiedener Priorität Leerzeichen nur um die Operatoren mit der *niedrigsten* Priorität zu setzen, um die Struktur besser sichtbar zu machen (z. B. `x = x*2 - 1` statt `x = x * 2 - 1`).  

Ich finde diese Regel unnötig kleinteilig und übertrieben. Sie zwingt den Programmierer, ständig über Operator-Prioritäten nachzudenken, nur um winzige visuelle Unterschiede zu erzeugen.

---

**8. Vergleiche mit `None` immer mit `is` oder `is not` durchführen, nie mit `==`**

PEP 8 verlangt strikt `is None` bzw. `is not None` und lehnt `== None` ab, weil `None` ein Singleton ist.  

In der Praxis ist `== None` in den meisten Fällen genauso korrekt und für viele intuitiver. 

