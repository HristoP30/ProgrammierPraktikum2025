## F1: Wo kann eine Variable mit `:=` initialisiert werden?

Innerhalb einer Funktion kann die Kurzzuweisung `:=` anstelle einer `var`-Deklaration mit implizitem Typ verwendet werden.

Außerhalb einer Funktion beginnt jede Anweisung mit einem Schlüsselwort (`var`, `func` usw.). Daher ist die `:=`-Schreibweise dort nicht verfügbar.

---

## F2: Mit diesem Hintergrundwissen: Was ist der Fehler im folgenden Codeabschnitt?

- `:=` kann nur innerhalb einer Funktion verwendet werden.  
- Die Typen stimmen nicht überein zwischen `int` und `int32`.