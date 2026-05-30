# Grundlagen JSON-Objekt

## JSON Syntax

Betrachtetes Objekt

```json
{
  "name": "John",
  "age": 30,
  "city": "New York",
  "isStudent": false,
  "hobbies": ["reading", "running", "cooking"]
}
```

---

### F1: Wie werden Schlüssel-Wert-Paare in JSON dargestellt?

Als `"schlüssel": wert`. Der Schlüssel ist ein String in doppelten Anführungszeichen, Schlüssel und Wert werden durch einen Doppelpunkt getrennt, die einzelnen Paare durch Kommas.

---

### F2: Welche Datentypen werden im JSON-Objekt verwendet?

Laut w3schools muss ein JSON-**Wert** einer der folgenden Datentypen sein:
 
- ein String (Zeichenkette)
- eine Number (Zahl)
- ein Object (JSON-Objekt)
- ein Array
- ein Boolean
- `null`
Im Beispielobjekt kommen davon vor: String (`"John"`, `"New York"`), Number (`30`), Boolean (`false`) und Array (`["reading", "running", "cooking"]`).

---

### F3: Wie werden Zeichenketten in JSON notiert?

In doppelten Anführungszeichen `"..."`. Einfache Anführungszeichen sind nicht erlaubt. Sonderzeichen werden mit `\` maskiert (z. B. `\"`, `\n`).

---

### F4: Wie werden Zahlen in JSON dargestellt?

Ohne Anführungszeichen, als Ganzzahl oder Gleitkommazahl, optional mit Vorzeichen und Exponent (z. B. `30`, `-1`, `3.14`, `1e5`). Dezimaltrennzeichen ist der Punkt. Führende Nullen und `NaN`/`Infinity` sind nicht erlaubt.

---

### F5: Wie werden boolesche Werte in JSON ausgedrückt?

Als `true` oder `false`, kleingeschrieben und ohne Anführungszeichen.

---

### F6: Wie werden Arrays in JSON notiert?

In eckigen Klammern `[ ]`, die Elemente durch Kommas getrennt. Ein Array ist eine geordnete Liste und kann Werte beliebigen Typs enthalten.

---

### F7: Welche Regeln gelten für das Formatieren von JSON?

Ein Objekt steht in `{ }`, Paare werden durch Kommas getrennt, Schlüssel und Wert durch einen Doppelpunkt. Schlüssel und Strings stehen in doppelten Anführungszeichen. Nach dem letzten Element darf **kein** Komma stehen (kein „trailing comma"). Leerzeichen, Zeilenumbrüche und Einrückung sind bedeutungslos und dienen nur der Lesbarkeit. Standard-Encoding ist UTF-8.

---

### F8: Warum wird JSON als „leichtgewichtig" bezeichnet?

Wegen der minimalen, einfachen Syntax mit wenig Overhead: kompakte Darstellung, keine schließenden Tags wie bei XML, schnell und einfach zu parsen sowie gut von Mensch und Maschine lesbar.

---

### F9: Was sind die wichtigsten Stärken und Schwächen im Vergleich von JSON, YAML und XML?

| Format | Stärken | Schwächen |
|--------|---------|-----------|
| **JSON** | Einfach, kompakt, von praktisch allen Sprachen unterstützt. Ideal für APIs und Datenaustausch | Keine Kommentare, keine eingebaute Schemavalidierung, kein Datumstyp |
| **YAML** | Sehr gut lesbar, erlaubt Kommentare, kompakt (Einrückung statt Klammern). Ideal für Konfigurationsdateien | Einrückungsempfindlich (fehleranfällig), komplexere Spezifikation, langsameres Parsen, Sicherheitsfallen |
| **XML** | Sehr ausdrucksstark: Schemas (XSD), Namespaces, Attribute, Validierung | Ausführlich/sperrig, viel Overhead durch Tags, von Hand mühsam zu lesen und zu schreiben |

---

### F10: Wie kann man bei JSON Kommentare einbinden?

Der JSON-Standard kennt **keine** Kommentare. Übliche Behelfslösungen: ein eigenes Feld wie `"_comment": "..."` verwenden, oder eine Erweiterung/Variante wie **JSONC** oder **JSON5** nutzen, die `//` und `/* */` erlauben. 