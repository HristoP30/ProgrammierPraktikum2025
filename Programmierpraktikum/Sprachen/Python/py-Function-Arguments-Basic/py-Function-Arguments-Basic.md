## F1: Was ist der Unterschied zwischen einem Parameter und einem Argument in Python?

Ein Parameter ist das, was in der Funktionsdefinition festgelegt wird (`num1`, `num2` usw.), und ein Argument ist der Wert, der an die Funktion übergeben wird.

---

## F2: "Ein Argument kann entweder die Rolle eines Positions- oder eines Schlüsselwortarguments einnehmen." Stimmt diese Aussage? Erklären Sie, indem Sie beide Arten von Argumenten kurz definieren und dies durch geeignete Beispiele in Python veranschaulichen.

- **Positionsargument:** Der Wert wird anhand seiner Position in der Argumentliste dem entsprechenden Parameter zugeordnet.
- **Schlüsselwortargument:** Der Wert wird explizit über den Parameternamen übergeben (`schlüssel=wert`). Die Reihenfolge spielt dabei keine Rolle.

```python
def func(a, b):
    print(f"a: {a}, b: {b}")
 
# Positionsargumente: Zuordnung über die Reihenfolge
func(10, 20)
 
# Schlüsselwortargumente: Zuordnung über den Namen
func(b=20, a=10)
```

---

## F3: Was sind Parameter mit Standardwerten? Gelten Argumente, die beim Funktionsaufruf an solche Parameter gebunden werden, eher als Positions- oder Schlüsselwortargumente? Überlegen Sie.

Parameter mit *default values* sind Parameter, denen in der Funktionsdefinition ein Fallback-Wert zugewiesen wird. Wird beim Aufruf kein Argument für diesen Parameter übergeben, wird automatisch der Standardwert verwendet.

```python
def potenz(basis, exponent=2):  # 'exponent' hat den Standardwert 2
    return basis ** exponent
 
print(potenz(5))     # Standardwert wird genutzt → 25
print(potenz(5, 3))  # Standardwert wird überschrieben → 125
```

> **Überlegung:** Ob ein Argument für einen Parameter mit Standardwert als Positions- oder Schlüsselwortargument gilt, hängt ausschließlich davon ab, *wie* es übergeben wird nicht davon, ob ein Standardwert vorhanden ist. Wird es über die Position übergeben, ist es ein Positionsargument; wird es über den Namen übergeben (`exponent=3`), ist es ein Schlüsselwortargument.

--- 

## F4: Finden Sie die Defekte in den folgenden Funktionsaufrufen. Geben Sie jeweils einen reparierten Aufruf an:

### 1. Positionsargument nach einem Schlüsselwortargument
 
```python
def foo(a, b, c):
    return a + b + c
 
# Fehlerhaft
print(foo(1, b=2, 3))
 
# Repariert: alle verbleibenden Parameter als Schlüsselwortargumente
print(foo(1, b=2, c=3))
```
 
### 2. Doppelte Zuweisung für denselben Parameter
 
```python
def foo(a, b, c):
    return a + b + c
 
# Fehlerhaft: 'b' wird doppelt belegt (einmal positional, einmal als Keyword)
print(foo(1, 2, b=3))
 
# Repariert: nur Positionsargumente verwenden
print(foo(1, 2, 3))
```
 
### 3. Positionsargument nach einem Schlüsselwortargument (mit Standardwert)
 
```python
def foo(a, b, c=0):
    return a + b + c
 
# Fehlerhaft
print(foo(a=1, b=2, 3))
 
# Repariert: Standardwert von 'c' wird genutzt
print(foo(a=1, b=2))
```

---

## F5: Überlegen Sie: Warum sollen überhaupt Positionsargumente vor Schüsselwortargumenten kommen?

Die Regel, dass Positionsargumente stets vor Schlüsselwortargumenten stehen müssen, dient der **Eindeutigkeit** und **Fehlerfreiheit** bei der Parameterauflösung.

---

## F6: Geben Sie für jede der folgenden Spezifikationen die jeweilige Signatur der Funktion taschenrechner() für einen einfachen Taschenrechner in Python an. Die Funktion soll einen mathematischen Operator (+, -, *, /) als String sowie zwei Eingabezahlen entgegennehmen.

### Variante 1: Nur Positionsargumente
``` python
def taschenrechner(operator, zahl1, zahl2, /):
```

### Variante 2: Nur Schlüsselwortargumente
``` python
def taschenrechner(*, num1, num2, operator):
```

### Variante 3: Operator als Schlüsselwort, Zahlen als Positionsargumente *(empfohlen)*
``` python
def taschenrechner(zahl1, zahl2, /, *, operator):
```

Variante 3 ist am sinnvollsten. Die beiden Eingabezahlen (zahl1, zahl2) sind natürliche Positionsargumente, man schreibt taschenrechner(5, 3, operator="+"). Das ist übersichtlich und intuitiv.

---

## F7: Würden Sie für folgenden Funktionen irgendwelche Beschränkungen der Argumentübergabe einführen? Begründen Sie. Bedenken Sie, wie gut oder schlecht man einem Argument seine Rolle ansehen kann.

### 1. `aktualisiere_student_adresse(matrikelnummer, neues_land, neue_stadt, neue_plz, neue_strasse, neue_hausnummer)`

``` python
def aktualisiere_student_adresse(matrikelnummer, *, neues_land, neue_stadt, neue_plz, neue_strasse, neue_hausnummer):
```

### 2. `formattiere_text(text, uppercase=False, reverse=False, strip=False, replace=None)`

Nein, keine zusätzliche Beschränkung nötig

### 3. `ist_rechtwinkliges_dreieck(seitenlaenge1, seitenlaenge2, seitenlaenge3)`

Nein, keine zusätzliche Beschränkung nötig
