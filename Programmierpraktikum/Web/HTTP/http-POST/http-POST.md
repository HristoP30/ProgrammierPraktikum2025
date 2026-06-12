### F1: Welche weiteren HTTP-Methoden gibt es neben GET und POST, und wofür werden sie typischerweise verwendet?

- HEAD: Wie GET, aber ohne Response-Body; dient zum Abrufen von Metadaten.
- PUT: Ersetzt eine Ressource vollständig durch die übermittelten Daten.
- DELETE: Löscht die angegebene Ressource.
- CONNECT: Baut einen Tunnel zu einem Server auf, z. B. über einen Proxy.
- OPTIONS: Fragt die verfügbaren Kommunikationsoptionen einer Ressource ab.
- TRACE: Führt einen Loopback-Test der Anfrage zur Diagnose durch.
- PATCH: Nimmt partielle Änderungen an einer Ressource vor.

---

### F2: Semantischer Unterschied zwischen GET und POST an einem Alltagsszenario. Warum ist die Methode jeweils korrekt, und was passiert bei der falschen?

Beispiel Online-Shop. Ruft ein Benutzer eine Produktseite auf, wird eine GET-Anfrage verwendet: Es werden nur Informationen über das Produkt abgerufen. GET ist hier korrekt, weil keine Daten auf dem Server verändert werden.

Bestellt der Benutzer das Produkt anschließend, wird eine POST-Anfrage verwendet: Die Bestelldaten werden an den Server gesendet und eine neue Bestellung wird angelegt. POST ist hier korrekt, weil die Anfrage den Zustand des Servers verändert.

Würde man für die Bestellung GET verwenden, könnten ein erneutes Laden der Seite oder ein gespeicherter Link versehentlich weitere Bestellungen auslösen. Würde man umgekehrt POST für die Produktseite verwenden, wäre die Anfrage nicht mehr wirkungsfrei, und die Vorteile von GET wie Caching und gefahrlose Wiederholung gingen verloren.

---

### F3: Wann verwendet man die verschiedenen Content-Type-Varianten? Vor- und Nachteile? Wann application/json statt application/x-www-form-urlencoded?

application/x-www-form-urlencoded

Verwendung:
- Standardformat für einfache HTML-Formulare
- Überträgt Daten als Schlüssel-Wert-Paare

Vorteile:
- Einfach und kompakt
- Von Browsern direkt unterstützt

Nachteile:
- Für komplexe Datenstrukturen ungeeignet
- Sonderzeichen müssen kodiert werden

application/json

Verwendung:
- APIs und Webanwendungen
- Überträgt Daten als JSON-Objekte

Vorteile:
- Unterstützt komplexe Datenstrukturen wie Objekte und Arrays
- Gut lesbar und flexibel

Nachteile:
- Muss als JSON verarbeitet werden
- Für einfache Formulare etwas aufwendiger

Ich würde application/json verwenden, wenn komplexe oder verschachtelte Daten übertragen werden sollen, z. B. Benutzerprofile, Warenkörbe oder API-Anfragen. Für einfache Formulare mit wenigen Eingabefeldern reicht application/x-www-form-urlencoded meist aus.