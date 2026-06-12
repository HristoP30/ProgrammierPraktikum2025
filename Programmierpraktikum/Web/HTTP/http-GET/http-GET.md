### F1: Was hat Sie von diesem Inhalt am meisten überrascht?

Am meisten hat mich überrascht, dass HTTP ein zustandsloses Protokoll ist: Der Server speichert zwischen zwei Anfragen von sich aus keine Sitzungsdaten. Obwohl man beim Surfen oft den Eindruck einer dauerhaften Verbindung hat, wird jede Anfrage grundsätzlich unabhängig behandelt. Interessant fand ich auch, dass HTTP-Nachrichten aus menschenlesbarem Text mit Headern und Body bestehen.

---

### F2: Eigenschaften "safe" und "idempotent" von GET: unabhängig oder impliziert eine die andere?

Eine Methode ist safe, wenn sie den Zustand des Servers nicht verändern soll. GET ruft nur Daten ab und ist daher safe.

Eine Methode ist idempotent, wenn mehrfaches Ausführen denselben Effekt hat wie einmaliges. Mehrere gleiche GET-Anfragen verändern den Serverzustand nicht zusätzlich.

Die beiden sind nicht dasselbe, aber safe impliziert idempotent: Eine Anfrage ohne Seiteneffekte kann auch bei mehrfacher Ausführung keinen zusätzlichen Effekt haben. Die Umkehrung gilt nicht. DELETE zum Beispiel ist idempotent, aber nicht safe, da es Daten löscht und den Zustand ändert.

---

### F3: RFC 2616, wo ist die Verbindlichkeit von `Host:` erklärt?

In Abschnitt 14.23 (Host). Dort steht:

"A client MUST include a Host header field in all HTTP/1.1 request messages."

---

### F4: Welche MIME-Types bekommt man bei PDF, JPG, MS-Word?

- PDF-Datei: application/pdf
- JPG-Bild: image/jpeg
- MS-Word-Datei: application/msword

Der MIME-Type beschreibt Typ und Format einer Ressource, damit der Browser weiß, wie er die Daten verarbeiten soll.

---

### F5: Warum gibt es `charset` im `Content-Type`, wenn es doch `Content-Encoding` gibt?

RFC 2616 trennt Content-Type und Content-Encoding.

In Abschnitt 14.17 steht:

"The Content-Type entity-header field indicates the media type of the entity-body sent to the recipient."

Content-Type beschreibt also, um welche Art von Inhalt es sich handelt (z. B. text/html). Als Parameter kann zusätzlich charset angegeben werden, um die Zeichenkodierung des Textes festzulegen.

In Abschnitt 14.11 steht:

"The Content-Encoding entity-header field is used as a modifier to the media-type."

Content-Encoding beschreibt dagegen nicht die Art des Inhalts, sondern zusätzliche Kodierungen oder Komprimierungen (z. B. gzip), die auf den Inhalt angewendet wurden.

Deshalb gibt es beide: Content-Type beschreibt den Inhalt selbst (samt Zeichenkodierung über charset), während Content-Encoding beschreibt, ob und wie dieser Inhalt zusätzlich kodiert oder komprimiert wurde.