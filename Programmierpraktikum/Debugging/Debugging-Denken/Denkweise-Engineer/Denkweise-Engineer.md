### F1:  Ist diese Methodik für Sie persönlich ein sinnvoller Ansatz zum Finden von Defekten? Begründung.

Ja. Hilfreich finde ich vor allem die Einteilung der Defekte nach Entstehungsphase (Konzeption, Ausdruck, Transkription), das gibt der Fehlersuche Struktur, und die Regel, den Entwurf vorher aufzuschreiben und prüfen zu lassen.
 
Ergänzen würde ich für mich automatisierte Tests, weil sie das "Versagen früh sichtbar machen" praktisch umsetzen.

---

### F2: In welchem der Schritte (Konzeption, Ausdruck, Transkription) tappen Sie persönlich besonders oft in Fehlerquellen? Warum?

Bei mir meist in der **Konzeptionsphase**: falsche Annahmen über Eingabe oder Zustand und übersehene logische Fälle. Diese Bugs sind tückisch, weil der Code sauber kompiliert, aber mein Problemverständnis unvollständig war. Tippfehler und rein sprachliche Fehler hingegen erkenne ich schnell, da die IDE sie aufspürt.

---

### F3: Welche Strategie aus 13.4 bis 13.6 möchten Sie verwenden, um Ihre Fehlerquellen zu minimieren? Warum diese?

Den Entwurf vorher kurz als Pseudocode aufschreiben und mit den Review-Fragen des Kapitels durchgehen ("Welche Annahmen mache ich? Sind sie gültig? Fehlen logische Fälle?"). Das macht meine Annahmen explizit, bevor ich code.

Zusätzlich einen kleinen **Prototyp** bauen: Laut Kapitel hat ein Prototyp alle Vorteile eines aufgeschriebenen Entwurfs und man kann ihn ausführen, um Denkfehler im Entwurf früh zu finden.

---

### F4: Kann man diese Fehlerquellen absolut verhindern? Warum?
 
Nein. Die Strategien senken das Risiko und decken Fehler früher auf, beseitigen aber die menschliche Fehlbarkeit nicht. Ziel ist das Aufspüren, nicht die Unfehlbarkeit, und kein Übersetzer kann die Absicht des Programmierers prüfen.

---

### F5: Vergleich der Conventions aus 13.5 mit PEP 8. Welche Regeln fehlen in PEP 8? Warum?

Vieles ist ähnlich: Zeilenlänge, Kommentare vor Definitionen, sprechende Namen, ein Statement pro Zeile und Leerzeichen um Operatoren.
 
Diese Regeln aus dem Buch stehen aber nicht in PEP 8:
- **Namen so wählen, dass man sie nicht vertippt oder verwechselt** (mindestens zwei Zeichen Unterschied, keine ähnlich aussehenden Zeichen, keine auf der Tastatur benachbarten Zeichen). PEP 8 sagt nur, man soll die Einzelbuchstaben `l`, `O` und `I` meiden.
- **Konkrete Beispielregeln für C++ und Java** (z. B. Header-Dateien, `switch`/`break`, `do-while` meiden). In Python gibt es diese Dinge gar nicht.
- **Klammern um Ausdrücke mit mehreren Operatoren**, damit der Vorrang klar ist.

Der Grund: PEP 8 ist eine Stil-Regelung nur für Python. Das Buch dagegen will allgemein Defekte vermeiden und gibt Regeln für mehrere Sprachen. Deshalb hat das Buch einerseits extra Regeln gegen Tippfehler und andererseits Beispiele aus C++/Java, die für Python nicht passen.