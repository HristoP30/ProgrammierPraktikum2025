F1: Rufen Sie testGo() in Ihrer main-Funktion auf. Was passiert — und warum ist das überraschend?

Ausgabe:
```
Hello world!
```

Programm endet sofort. Die verzögerte Nachricht "Hello world delayed!" wird nie angezeigt.

Warum ist das überraschend?
Weil nur eine Zeile gedruckt wird und die verzögerte Nachricht (trotz go und 2 Sekunden Sleep) komplett fehlt.