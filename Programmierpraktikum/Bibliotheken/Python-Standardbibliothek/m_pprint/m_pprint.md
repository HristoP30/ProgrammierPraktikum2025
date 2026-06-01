### F1: Ist die Ausgabe von `print(data)` sinnvoll lesbar?
 
Nein, nicht wirklich. `print()` gibt die gesamte Datenstruktur in einer einzigen langen Zeile aus. Verschachtelte Dictionaries und Listen laufen ineinander, es gibt keine Einrückung und keine Zeilenumbrüche. Bei so vielen Datensätzen ist das praktisch unlesbar.

---
 
### F2: Wie könnte eine Funktion mit `print()` eine besser lesbare Ausgabe erzeugen? Welche Herausforderungen treten auf?
 
Die Funktion müsste die Datenstruktur **rekursiv** durchlaufen: für jedes Dictionary die Schlüssel-Wert-Paare einzeln auf eigene Zeilen schreiben, für jede Liste die Elemente einzeln, und bei jeder weiteren Verschachtelungsebene die Einrückung erhöhen.
 
Herausforderungen:
- Die **Verschachtelungstiefe** muss mitgezählt werden, um richtig einzurücken.
- Verschiedene **Datentypen** (dict, list, str, int, bool) müssen unterschiedlich behandelt werden.
- Sehr **lange Werte oder Listen** sollten umgebrochen werden, ohne die Lesbarkeit zu zerstören.
- Sonderfälle wie leere Strukturen oder `None` müssen abgefangen werden.
