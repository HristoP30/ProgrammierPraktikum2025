### F1: In der Aufgabe zu Medien haben wir uns bereits verschiedene Elemente und ihre Attribute angesehen. Welches Attribut haben wir jeweils für die Elemente `<a>` und `<img>` verwendet? Wie modifizieren die Attribute das jeweilige HTML-Element?

Beim `<a>`-Element das Attribut `href`. Es legt fest, auf welche Seite oder Ressource der Link verweist. Ohne `href` wäre das Element kein funktionierender Hyperlink.
 
Beim `<img>`-Element die Attribute `src` und `alt`. `src` gibt den Pfad oder die URL zum Bild an. `alt` enthält eine Alternativbeschreibung, die angezeigt oder vorgelesen wird, wenn das Bild nicht geladen werden kann oder ein Screenreader verwendet wird.

---

### F2: Schauen Sie sich die Dokumentation zum Bild- und Anker-Element auf MDN an. Welche Verwendung haben das target-Attribut und das alt-Attribut?

Das `target`-Attribut wird beim `<a>`-Element verwendet. Es legt fest, in welchem Browserkontext ein Link geöffnet wird. `target="_blank"` öffnet den Link in einem neuen Tab oder Fenster, `_self` im aktuellen Tab.
 
Das `alt`-Attribut wird beim `<img>`-Element verwendet. Es enthält einen Alternativtext, der angezeigt wird, wenn das Bild nicht geladen werden kann, und von Screenreadern vorgelesen werden kann. So verbessert es die Barrierefreiheit.
---

### F3: Einige Attribute werden in mehreren Elementen verwendet, obwohl sie keine Universal-Attribute sind. Recherchieren Sie beispielsweise in der Attribut-Kategorie auf SelfHTML zu den Attributen href, name, colspan und src. In welchen Elementen können sie verwendet werden? Was ist ihr Zweck?

href: in den Elementen `a`, `area`, `base` und `link`. Gibt das Verweisziel als URL an, also auf welche Ressource oder Seite verwiesen wird.
 
name: unter anderem in `input`, `textarea`, `select`, `button`, `form`, `iframe` und `map`. Weist einem Element einen Namen zu, damit es z. B. beim Absenden eines Formulars eindeutig identifiziert werden kann.
 
colspan: in `td` und `th`. Gibt an, über wie viele Spalten sich eine Tabellenzelle erstreckt.
 
src: in `audio`, `embed`, `iframe`, `img`, `input`, `script`, `source`, `track` und `video`. Verweist auf die Quelle einer Datei, z. B. Bild, Video, Audio oder Skript.