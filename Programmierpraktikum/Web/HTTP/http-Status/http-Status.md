### F1: In welchen Situationen sendet ein Server `100 Continue`? Typisches Szenario und warum nützlich?

`100 Continue` wird häufig bei großen POST- oder PUT-Anfragen verwendet. Der Client sendet zunächst nur die Header. Akzeptiert der Server die Anfrage, antwortet er mit `100 Continue`, und der Client sendet danach den eigentlichen Request-Body.

Das ist nützlich, weil große Datenmengen nicht unnötig übertragen werden müssen, wenn der Server die Anfrage ohnehin ablehnen würde.

---

### F2: Unterschied zwischen `200 OK` und `204 No Content`? Wann welchen? Beispiele?

`200 OK` bedeutet, dass die Anfrage erfolgreich war und eine Antwort mit Inhalt zurückgegeben wird.

`204 No Content` bedeutet, dass die Anfrage erfolgreich war, aber kein Inhalt zurückgegeben wird.

Beispiel für `200 OK`: Abrufen einer Produktseite per GET.

Beispiel für `204 No Content`: Erfolgreiches Löschen einer Ressource per DELETE ohne weitere Rückgabe.

---

### F3: Subtile Unterschiede zwischen `301`, `302` und `303`? Warum ist das in der Praxis wichtig?

`301 Moved Permanently` bedeutet, dass eine Ressource dauerhaft unter einer neuen URL verfügbar ist.

`302 Found` bedeutet, dass die Umleitung nur vorübergehend ist.

`303 See Other` weist den Client an, die neue Adresse mit einer GET-Anfrage aufzurufen. Das wird häufig nach einem erfolgreichen POST verwendet.

Die Unterscheidung ist wichtig, weil Browser, Suchmaschinen und APIs unterschiedlich auf dauerhafte, temporäre und POST-zu-GET-Umleitungen reagieren.

---

### F4: Unterschied zwischen `301` und `308`? Warum wurden 307/308 eingeführt?

Sowohl `301 Moved Permanently` als auch `308 Permanent Redirect` beschreiben eine dauerhafte Umleitung.

Bei `301` können Browser die HTTP-Methode ändern, beispielsweise von POST zu GET.

`308 Permanent Redirect` garantiert, dass die ursprüngliche HTTP-Methode und der Request-Body erhalten bleiben.

`307` und `308` wurden eingeführt, damit HTTP-Methode und Request-Body bei Umleitungen eindeutig erhalten bleiben.

---

### F5: POST an einen Endpunkt, der nur GET akzeptiert, welcher Statuscode?

`405 Method Not Allowed`, da die Ressource existiert, die verwendete HTTP-Methode aber nicht erlaubt ist.

---

### F6: Client überschreitet das Rate Limit, welcher Statuscode?

`429 Too Many Requests`, da der Client mehr Anfragen sendet als erlaubt.

---

### F7: Webserver wegen Festplattendefekt nicht verfügbar, welcher Statuscode?

`503 Service Unavailable`, da der Dienst vorübergehend nicht verfügbar ist.

---

### F8: Streaming-Dienst, ordnen Sie die Situationen den Statuscodes zu.

a) Startseite erfolgreich aufgerufen: `200 OK`, da die Anfrage erfolgreich verarbeitet wurde.

b) Upstream-Streaming-Server antwortet bei Überlastung nicht rechtzeitig: `504 Gateway Timeout`, da ein vorgelagerter Server nicht rechtzeitig geantwortet hat.

c) Unerwarteter Fehler in der Videotranscodierung: `500 Internal Server Error`, da ein interner Serverfehler aufgetreten ist.

d) Serie, die vor Monaten entfernt wurde, wird aufgerufen: `404 Not Found`, da die Ressource nicht mehr verfügbar ist.

e) Werbeaktion verschiebt einen Trailer vorübergehend auf eine andere URL: `302 Found`, da die Umleitung nur temporär ist.

f) Serie dauerhaft auf eine neue URL verschoben: `301 Moved Permanently`, da die Ressource dauerhaft verschoben wurde.