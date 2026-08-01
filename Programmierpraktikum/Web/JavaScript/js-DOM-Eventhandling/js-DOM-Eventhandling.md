### *F1: Vergleichen Sie: Was wird angezeigt? Was passiert beim falschen Property?*

Mit `value` liest man den Inhalt von Eingabefeldern wie `<input>` aus.

Mit `textContent` liest oder ändert man reinen Text in HTML-Elementen.

Mit `innerHTML` kann man dagegen HTML-Code einfügen oder auslesen.

Bei `textContent` erscheinen HTML-Tags als ganz normaler Text. Ein Beispiel:

```javascript
element.textContent = "<strong>Fehler:</strong> Bitte Name eingeben";
```

Angezeigt wird dann:

```text
<strong>Fehler:</strong> Bitte Name eingeben
```

Bei `innerHTML` wird derselbe Text als HTML gelesen. Dann erscheint:

**Fehler:** Bitte Name eingeben

Nimmt man das falsche Property, bekommt man ein unerwartetes Ergebnis. Liest man ein Eingabefeld zum Beispiel mit `textContent` statt mit `value` aus, ist das Ergebnis ein leerer String. Ein `<input>` hat nämlich keinen Textinhalt. Nimmt man umgekehrt `innerHTML` für reinen Text, werden HTML-Tags ausgeführt. Das will man meistens nicht.

---

### *F2: Erklären Sie den Unterschied: Wann verwendet man click, input oder change als Eventtyp? Was passiert jeweils und worin unterscheiden sie sich in der Praxis?*

Die drei Eventtypen reagieren auf verschiedene Aktionen der Benutzer.

**click** nimmt man, wenn jemand auf ein Element klickt. Zum Beispiel auf einen Button. Das Event kommt genau beim Klick. Es passt gut zum Absenden, Löschen oder Starten einer Funktion.

Beispiel:

```javascript
button.addEventListener("click", funktion);
```

**input** kommt bei jeder Änderung in einem Eingabefeld. Es wird sofort ausgelöst, wenn der Benutzer tippt oder etwas löscht. Das passt gut zu Live-Anzeigen und zur Prüfung der Eingabe in Echtzeit.

Beispiel:

```javascript
input.addEventListener("input", funktion);
```

**change** kommt erst, wenn die Eingabe fertig ist. Bei Textfeldern passiert das meistens erst beim Verlassen des Feldes. Bei Auswahlfeldern und Checkboxen kommt das Event, sobald eine neue Auswahl feststeht.

Beispiel:

```javascript
input.addEventListener("change", funktion);
```

In der Praxis gilt:

- `click`: Reaktion auf einen Klick, z. B. auf einen Button.
- `input`: Reaktion auf jede einzelne Änderung während der Eingabe.
- `change`: Reaktion erst nach Abschluss einer Änderung.