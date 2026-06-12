### F1: Ist jeder Defekt auf eine falsche Programmierung zurückzuführen?

Nein. Ein Defekt kann auch aus einer fehlerhaften oder unvollständigen **Spezifikation**, einem **Anforderungsmissverständnis** oder einem **Konfigurations-/Umgebungsfehler** entstehen. Der Code kann korrekt das umsetzen, was verlangt wurde, aber das Verlangte war schon falsch. Auch externe Ursachen (z. B. fehlerhafte Bibliotheken oder Hardware) können Defekte bedingen.

---

### F2: Wie realistisch ist es, ein komplexes Programm zu haben, dass keine Defekte hat?

Praktisch unrealistisch. Mit steigender Komplexität wächst die Zahl möglicher Zustände und Kombinationen so stark, dass sich nicht alle vollständig testen lassen. Reale komplexe Software enthält fast immer noch unentdeckte Defekte.

---

### F3: Warum folgt aus einem Fehler nicht zwangsläufig ein Defekt? Beschreiben Sie ein Beispiel.

Ein Fehler (menschlicher Irrtum) führt nur dann zu einem Defekt, wenn er tatsächlich in das Produkt gelangt. Wird der Irrtum vorher bemerkt und korrigiert, entsteht kein Defekt.

Beispiel: Eine Entwicklerin vertippt sich beim Schreiben einer Zeile (Fehler), bemerkt den Tippfehler aber sofort beim Tippen und korrigiert ihn, bevor der Code gespeichert oder ausgeliefert wird. Der Fehler ist passiert, aber es ist nie ein Defekt im Code entstanden.

---

### F4: Versagen nur auf einer von zwei Plattformen (Windows/Linux), reproduzierbar. Typischer Grund?

Ein typischer Grund sind **plattformabhängige Unterschiede im Betriebssystem**, zum Beispiel:

- unterschiedliche **Pfadtrennzeichen** (`\` unter Windows, `/` unter Linux) oder Groß-/Kleinschreibung von Dateinamen (Linux unterscheidet, Windows meist nicht),
- unterschiedliche **Zeilenenden** (CRLF vs. LF),
- abweichende **Standardbibliotheken, Systemaufrufe oder Default-Encodings**.

Der Defekt steckt also im Code (z. B. ein fest verdrahtetes `\`), wirkt sich aber nur auf der Plattform aus, deren Eigenheit er verletzt.

---

### F5: Sind alle Akzeptanzkriterien im manuellen Test praktikabel überprüfbar?

Nicht alle direkt. Das Kriterium **"sperrt das Konto nach drei fehlgeschlagenen Versuchen für 24 Stunden"** ist im manuellen Test unpraktisch, weil man 24 Stunden warten müsste, um die Entsperrung zu prüfen.

Umformulierung (praktikabel testbar): "Das System sperrt das Konto nach drei aufeinanderfolgenden fehlgeschlagenen Anmeldeversuchen. Beim nächsten Versuch innerhalb der Sperrzeit wird eine entsprechende Sperr-Meldung mit Angabe der verbleibenden Sperrdauer angezeigt." So lässt sich der Sperrzustand sofort prüfen, ohne die volle Dauer abzuwarten.

---

### F6: Welche Szenarios beschreiben ein Versagen?

- **S1:** Kein Versagen. Der Login mit gültigen Daten und die Weiterleitung aufs Profil entsprechen den AKs. (Anmerkung: "Benutzername" statt E-Mail, laut AKs ist die E-Mail das Anmeldemerkmal)
- **S2:** Kein Versagen. Bei falschem Passwort eine Fehlermeldung anzuzeigen und nicht weiterzuleiten entspricht den AKs.
- **S3:** Kein Versagen. Gültige E-Mail + gültiges Passwort führt korrekt zum Profil.
- **S4: Versagen.** Laut AK soll nach erfolgreicher Anmeldung die **Nutzer-Profilseite** erscheinen, nicht die Administrator-Seite. Die Weiterleitung ist falsch.
- **S5: Versagen.** Die Weiterleitung erfolgt zwar zur richtigen Seite, aber erst nach einer Stunde. Eine derart lange Verzögerung verletzt die erwartete (sofortige) Reaktion nach erfolgreicher Anmeldung.

---

### F7: Zusätzliches Akzeptanzkriterium für das letzte Szenario (S5)

"Nach erfolgreicher Anmeldung wird der Nutzer innerhalb von höchstens 3 Sekunden auf die Nutzer-Profilseite weitergeleitet." Damit ist die zulässige Reaktionszeit eindeutig festgelegt und S5 ist unstrittig ein Versagen.

---

### F8: Konkreter Problembericht zu einem der entdeckten Versagen (S4)

**Titel/ID:** [LOGIN] Falsche Weiterleitung nach erfolgreicher Anmeldung (Administrator- statt Profilseite)
 
**Schweregrad:** Hoch (sicherheitsrelevant: Nutzer gelangt auf Admin-Bereich)
 
**Priorität:** Hoch (sollte sofort behoben werden, da Sicherheitsrisiko)
 
**Umgebung:** Portal-Login, Version X.Y, Browser/Plattform Z
 
 
**Schritte zum Reproduzieren:**
1. Gültige E-Mail-Adresse eingeben.
2. Zugehöriges gültiges Passwort eingeben.
3. Auf "Anmelden" klicken.
**Erwartetes Ergebnis:** Der Benutzer wird auf seine Nutzer-Profilseite weitergeleitet.
 
**Tatsächliches Ergebnis:** Der Benutzer wird auf die Seite des Portal-Administrators weitergeleitet.
 
**Reproduzierbarkeit:** Tritt bei jedem Anmeldeversuch auf (100 %).
 
**Anhänge:** Screenshot der falschen Weiterleitungsseite.

---

### F9: Zwei Problemberichte, vermutlich gleicher Defekt, unterschiedlich gut beschrieben. Was tun?

Die beiden Berichte als **Duplikate zusammenführen**. Dabei den **besser beschriebenen** als Grundlage nehmen und nützliche Zusatzinfos aus dem schwächeren ergänzen, sodass alle Hinweise an einer Stelle stehen. So vermeidet man Doppelarbeit, und die Entwickler_innen haben den vollständigsten Kontext für das Debugging.