### F1: Wichtigster Unterschied zwischen `match()`, `fullmatch()` und `search()`
 
| Funktion | Wo wird gematcht? |
|----------|-------------------|
| `match()` | Nur am **Anfang** des Strings. |
| `fullmatch()` | Der **gesamte** String muss passen. |
| `search()` | **Irgendwo** im String (erster Treffer). |

---

### F2: Welche Funktion passt zu welchem Szenario?

| Szenario | Funktion | Grund |
|----------|----------|-------|
| Gültige E-Mail-Adresse prüfen | `fullmatch` | Der komplette String muss dem Muster entsprechen. |
| Text enthält ein Wort mit Umlaut? | `search` | Irgendwo im Text reicht. |
| Artikelcode beginnt mit 4 Ziffern? | `match` | Nur der Anfang ist relevant. |

---

### F3: Wann ist `finditer()` besser als `findall()`?
Wenn es **sehr viele Treffer** gibt. `finditer()` liefert einen Iterator und erzeugt die Match-Objekte erst nach und nach, statt wie `findall()` alle Treffer gleichzeitig in einer Liste im Speicher zu halten. Das spart Speicher bei großen Datenmengen.

--- 

### F4: Drei häufig genutzte Flags mit Beispiel

| Flag | Beispiel |
|------|----------|
| `re.IGNORECASE` | `re.search(r"error", text, re.IGNORECASE)` findet "Error", "ERROR", "error". |
| `re.MULTILINE` | `re.findall(r"^\w+", text, re.MULTILINE)` lässt `^` auf jeden Zeilenanfang passen. |
| `re.DOTALL` | `re.search(r"start.*end", text, re.DOTALL)` lässt `.` auch Zeilenumbrüche matchen. |

---

### F5: Wäre `re.compile()` in dieser Aufgabe sinnvoll?
Nein. Die Ausdrücke werden hier meist nur einmal auf einen kleinen Log-String angewendet. Ein Vorteil entsteht erst, wenn man denselben Ausdruck sehr oft auf viele Eingaben anwendet.