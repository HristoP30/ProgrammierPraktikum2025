### F1: Nach wie vielen Verschachtelungen bricht Python ab (`sys.getrecursionlimit`)? Wann ist das ein Problem?
 
Der Standardwert ist **1000**. Das kann ein Problem sein, wenn eine Funktion sich sehr oft selbst aufruft, zum Beispiel bei tiefen Baumstrukturen. Dann kommt ein `RecursionError`.
 
---
 
### F2: Ein unbekanntes Modul aus `sys.modules` erklären
 
Modul: **`zipimport`**
 
Dieses Modul erlaubt es Python, andere Module direkt aus einer `.zip`-Datei zu laden, ohne sie vorher zu entpacken.
 
---
 
### F3: Welcher der `sys.path`-Einträge ist der Ort der Module, die Sie mit `pip` zusätzlich installiert haben?
 
```
/usr/local/lib/python3.13/dist-packages
```