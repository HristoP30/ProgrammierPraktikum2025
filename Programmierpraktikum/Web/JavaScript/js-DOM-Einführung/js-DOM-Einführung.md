### *F1: Recherchieren Sie den Unterschied zwischen undefined und null in JavaScript. Warum sind beide notwendig?*

`undefined` heißt: Eine Variable hat noch keinen Wert bekommen. Oder der Wert existiert gar nicht. `null` setzt man dagegen selbst. Es heißt: Hier soll absichtlich kein Wert stehen.

Man braucht beide, weil sie verschiedene Fälle beschreiben. Mit `undefined` erkennt JavaScript, dass etwas noch nicht gesetzt wurde. Mit `null` sagt man: Der Wert ist mit Absicht leer. So kann ein Programm zwei Dinge unterscheiden. Einmal einen fehlenden Wert und einmal einen bewusst leeren Wert.

---

### *F2: In welchen Fällen ist es sinnvoll, anonyme Funktionen statt klassischer Funktionen zu nutzen?*

Anonyme Funktionen sind gut, wenn man eine Funktion nur einmal braucht. Sie braucht dann keinen eigenen Namen. Das kommt oft bei Ereignissen und Callbacks vor. Typische Beispiele sind `setTimeout()`, `map()` oder `filter()`. Der Code wird dadurch kürzer und übersichtlicher. Man muss keine zusätzliche Funktion mit Namen schreiben.

Klassische Funktionen sind besser, wenn man die Funktion mehrmals benutzt. Ein klarer Name hilft außerdem beim Lesen. Man sieht dann schneller, was das Programm tut.

---

### *F3: Erklären Sie in eigenen Worten, warum es in JavaScript sowohl == als auch === gibt. Geben Sie Beispiele, in denen der Unterschied relevant wird und entscheiden Sie: Sollte man == überhaupt noch verwenden?*

Es gibt beide, weil sie unterschiedlich vergleichen. `==` wandelt die Typen vorher automatisch um. `===` vergleicht Wert und Datentyp direkt. Darum liefert `==` manchmal überraschende Ergebnisse.

Ein Beispiel: `'5' == 5` ergibt `true`. Die Zeichenkette wird vorher in eine Zahl umgewandelt. `'5' === 5` ergibt dagegen `false`, weil die Datentypen verschieden sind. Noch ein Beispiel: `null == undefined` ist `true`. Aber `null === undefined` ist `false`.

Meistens sollte man `===` nehmen. Der Vergleich ist eindeutiger und überrascht seltener. `==` braucht man heute nur noch in wenigen Fällen. Zum Beispiel dann, wenn man die Typumwandlung wirklich möchte.

---

### *F4: Untersuchen Sie den Unterschied zwischen innerHTML und textContent in JavaScript. Erklären Sie, wofür man die beiden Eigenschaften verwendet, und wann welche besser geeignet ist. Geben Sie je ein Beispiel, in dem innerHTML sinnvoll ist, und eines, in dem textContent vorzuziehen ist. Erklären Sie allgemein, in welchen Fällen man innerHTML vermeiden sollte.*

Mit `innerHTML` liest oder ändert man den HTML-Code in einem Element. Der Inhalt wird dabei als HTML verstanden.

`textContent` arbeitet nur mit reinem Text. HTML-Tags bleiben dabei ganz normaler Text.

`innerHTML` ist sinnvoll, wenn man neue HTML-Elemente einfügen will. Beispiel:

```javascript
document.getElementById("info").innerHTML =
    "<strong>Willkommen bei ProPy!</strong>";
```

Hier wird ein HTML-Tag eingefügt. Der Text erscheint fett.

`textContent` ist besser, wenn man nur Text anzeigen will. Beispiel:

```javascript
document.getElementById("info").textContent =
    "Willkommen bei ProPy!";
```

Der Text erscheint genau so, wie er dasteht. Er wird nicht als HTML gelesen.

`innerHTML` sollte man meiden, wenn der Inhalt von Benutzern kommt. Auch bei reinem Text braucht man es nicht. `innerHTML` führt HTML-Code aus. Das kann gefährlich sein, wenn jemand schädlichen Code einschleust. Für normalen Text ist `textContent` deshalb sicherer und besser geeignet.