## F1: Bestimmen Sie anhand der Ausgaben das vernünftigste Encoding zu jeder Datei.

* **datei1:** `utf-8`
  * *Begründung:* Der deutsche Text samt Umlauten und "ß" wird nur hier komplett fehlerfrei dargestellt. Es ist der heutige Standard.
* **datei2:** `iso-8859-1` (Latin-1)
  * *Begründung:* UTF-8 liefert hier Fehler (Ersatzzeichen), aber das alte westeuropäische Standard-Encoding `iso-8859-1` zeigt alle deutschen Zeichen korrekt an.
* **datei3:** `cp500` (EBCDIC)
  * *Begründung:* In allen Standard-Formaten ist der Text ein Chaos aus unlesbaren Zeichen. Dies ist ein spezielles Format für alte IBM-Großrechner.
* **datei4:** `iso-8859-9` (Latin-5 / Türkisch)
  * *Begründung:* Die Datei enthält den türkischen Text "Günaydın" mit einem punktlosen "ı". Das westeuropäische `iso-8859-1` macht daraus fälschlicherweise ein "ý", nur das türkische `iso-8859-9` stellt es richtig dar.