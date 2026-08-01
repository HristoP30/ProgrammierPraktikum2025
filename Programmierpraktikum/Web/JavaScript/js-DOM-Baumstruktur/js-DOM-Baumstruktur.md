### *F1: Welche Informationen liefert childNodes, die children nicht liefert? Beschreiben Sie den Unterschied.*

`childNodes` liefert alle Kindknoten eines Elements. Dazu gehören HTML-Elemente, Textknoten und Kommentare. Auch Leerzeichen und Zeilenumbrüche zählen als Textknoten.

`children` liefert nur die HTML-Elemente. Textknoten und Kommentare werden dabei nicht berücksichtigt.

Ein Beispiel:

```html
<p>Ein <strong>wichtiger</strong> Text.</p>
```

Hier enthält `childNodes` drei Knoten. Das sind der Textknoten `"Ein "`, das `<strong>`-Element und der Textknoten `" Text."`. `children` enthält dagegen nur das `<strong>`-Element.

`childNodes` ist also nützlich, wenn man den kompletten DOM-Baum mit Text und Kommentaren untersuchen will. `children` ist besser geeignet, wenn man nur mit HTML-Elementen arbeiten möchte.

---

### *F2: In welchen Fällen braucht man eine Schleife über mehrere Elemente, wann reicht ein einzelner Zugriff wie document.getElementById(...)?*

Ein einzelner Zugriff mit `document.getElementById(...)` reicht aus, wenn nur ein bestimmtes Element bearbeitet werden soll. Man kann damit zum Beispiel einen einzelnen Absatz ändern oder einen bestimmten Button ansprechen. Die Methode liefert immer nur ein Element zurück.

Eine Schleife braucht man, wenn mehrere Elemente auf einmal bearbeitet werden sollen. Das ist zum Beispiel der Fall, wenn alle Listeneinträge eingefärbt oder mit einem Symbol versehen werden sollen. Dazu wählt man die Elemente mit `querySelectorAll(...)` aus. Das Ergebnis ist eine Liste von Elementen. Diese Liste geht man dann in einer Schleife durch und bearbeitet jedes Element einzeln.

Kurz gesagt: Für ein einzelnes bekanntes Element genügt `getElementById(...)`. Für mehrere Elemente derselben Art ist eine Schleife sinnvoll.