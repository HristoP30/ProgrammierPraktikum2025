## F1: Was ist die Beziehung zwischen Objekten und Werten von "Variablen"?

Variablen referenzieren auf Werte/Objekte. Ein Name ist nur ein "Pfeil", der auf ein Objekt zeigt.

---

## F2: was ist der Unterschied zwischen folgenden beiden Zuweisungsvarianten?

**a) `x = 5`**

**b) `x = int(5)`**

Es gibt keinen Unterschied.
In beiden Fällen wird der Name x an das Integer-Objekt mit dem Wert 5 gebunden.

---

## F3: Betrachten Sie wieder die Variante b) aus der vorherigen Frage. Normalerweise nutzen wir die Funktion `int()`, wenn wir den Datentyp eines Wertes umwandeln möchten. Gilt somit `int()` als Konstruktor der Klasse `int` oder einfach als eine eingebaute Funktion zur Typumwandlung?

int(5) ist eine Funktion, die ein Integer-Objekt liefert.

---

## F4: Was ist im Video damit gemeint, dass Speicher in Python "dynamisch" verwaltet wird?

Der Speicher wird dynamisch verwaltet, was bedeutet, dass Werte so lange bestehen bleiben, bis keine Verweise mehr auf sie vorhanden sind.

--- 

## F5: Welcher Name zeigt auf den Wert 5, nachdem wir diesen Code ausführen?

``` python
    x = 5
    y = 3
    x += y
```
Kein Name zeigt mehr auf den Wert 5.
x wurde durch x += y neu gebunden (rebound) an das neue Integer-Objekt 8.
Der ursprüngliche Wert 5 hat jetzt keine Referenzen mehr und wird irgendwann vom Garbage Collector entfernt.


---

## F6: Was ist mit "mutable aliasing" gemeint?

Mutable aliasing tritt auf, wenn mehrere Namen auf dasselbe mutable Objekt (z. B. eine Liste) zeigen.
Wird das Objekt über einen der Namen verändert (z. B. mit `.append()`), sehen alle Namen die Veränderung.
Das führt oft zu unerwarteten Effekten, weil man denkt, man hätte eine Kopie gemacht aber Assignment kopiert nie Daten.

---

## F7: Betrachten Sie folgenden Code:

``` python
    mylist = [5, 12]
    mylist2 = mylist
    mylist[0] = 1
```
**a) Worauf zeigt der Name mylist2, nachdem wir den Code laufen lassen? Warum?**

mylist2 zeigt auf dieselbe Liste wie mylist.
Beide Namen referenzieren dasselbe Listen-Objekt

**b) Welcher Name zeigt auf das int-Objekt mit dem Wert 5, nachdem wir den Code laufen lassen? Warum?**

Kein Name zeigt mehr auf das Integer-Objekt mit dem Wert 5.
Durch `mylist[0] = 1` wurde das erste Element der Liste *mutiert*

---

## F8: Was sind "immutable values" ganz genau und welche Datentypen sind in Python "immutable"?

Immutable values sind Werte, die nicht verändert werden können. Es gibt keine Methoden, die ihren Inhalt ändern.
Immutable Typen:
- **Integers**
- **Floats**
- **Strings**
- **Tuples**

---

## F9: Was machen wir eigentlich, wenn wir den Wert einer Variable ändern? Und was passiert mit dem ursprünglichen Wert dieser Variable nach der Änderung?

Wir *rebind* den Namen an ein anderes Objekt.
Der ursprüngliche Wert bleibt unverändert bestehen, solange noch mindestens eine Referenz darauf existiert. Verliert er alle Referenzen, wird er gelöscht.

---

## F10: Wird die Definition von "Ändern" beeinflusst, wenn wir mit "mutable" Datentypen arbeiten? Wenn ja, wie genau?

Ja. Bei mutablen Typen (z. B. `list`, `dict`) kann man das Objekt mutieren, ohne den Namen neu zu *rebind*.
Dann sehen alle Namen, die auf dasselbe Objekt zeigen, die Änderung.

---

## F11: Geben Sie ein kleines Python-Beispiel für eine "Änderung" eines "veränderlichen" Datentyps, wo dabei ein neues Objekt erstellt wird.

``` python
nums = [1, 2, 3]
nums = nums + [7, 8]
```

---

## F12: Beschreiben Sie in eigenen Worten, was „Dynamic Typing“ in Python bedeutet.

Dynamic Typing bedeutet, dass Namen keine Typen haben nur die Werte/Objekte haben Typen.

---

## F13: Betrachten Sie den folgenden Code:

``` python
    mylist = [0, 3, 7]
    x = mylist[2]
    y = x
```
**a) Worauf zeigt hier der Name `y`?**

y zeigt auf dasselbe Integer-Objekt `7` wie `x`.

**b) Welche Namen zeigen auf das Element `7` in der Liste `mylist`?**

`x` & `y`

---

## F14: Zeigen `x` und `y` im Folgenden Code auf dasselbe Objekt mit dem Wert 10? Wieso?

``` python
    x = 10
    y = x
    y = 10
```
Ja, sie zeigen auf dasselbe Objekt

Integers sind immutable. Wenn man y = 10 schreibt, wird y an das Integer-Objekt mit Wert 10 gebunden. Da Python kleine Integer intern oft cached, zeigt y danach auf dasselbe Objekt wie x.
Mit id() oder is kann man das überprüfen und ist True.

---

## F15: Fassen Sie zusammen, was Sie gelernt haben, indem Sie in eigenen Worten erklären, was gemeint ist, wenn wir sagen, "Variablen sind einfach Namen, die auf Objekte verweisen".

In Python gibt es keine „Variablen“ als feste Speicherboxen. Stattdessen gibt es Namen, die wie Pfeile auf Objekte (die eigentlichen Werte) zeigen.
