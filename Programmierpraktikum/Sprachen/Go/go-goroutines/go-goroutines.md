### F1: Rufen Sie testGo() in Ihrer main-Funktion auf. Was passiert — und warum ist das überraschend?

Ausgabe:
```
Hello world!
```

Programm endet sofort. Die verzögerte Nachricht "Hello world delayed!" wird nie angezeigt.

Warum ist das überraschend?
Weil nur eine Zeile gedruckt wird und die verzögerte Nachricht (trotz go und 2 Sekunden Sleep) komplett fehlt.


---

### F2:Nennen Sie ein Beispiel aus dem Alltag (außerhalb der IT), bei dem Aufgaben sequentiell abgearbeitet werden müssen, und eines, bei dem Nebenläufigkeit sinnvoller ist.

Ein gutes Beispiel für eine sequenzielle Aufgabe ist das Singen eines Liedes allein. Der Sänger muss eine Strophe nach der anderen in der richtigen Reihenfolge singen. Er kann nicht den Refrain und die zweite Strophe gleichzeitig singen.

Andererseits ist das Singen in einem Chor ein gutes Beispiel für Nebenläufigkeit. Viele Sänger führen gleichzeitig verschiedene Stimmen aus (Sopran, Alt, Tenor, Bass). Dadurch können sie zusammen einen reichen und schönen Klang erzeugen, der nicht möglich wäre, wenn sie nacheinander singen würden.

---

### F3: Stellen Sie sich vor, Sie sind der Scheduler. Sie verwalten 3 Threads, die alle gleichzeitig laufen wollen — aber Sie haben nur eine CPU. Was ist der Unterschied, wenn die Threads selbst entscheiden, wann sie pausieren — versus, wenn Sie entscheiden?

Wenn die Threads selbst entscheiden, wann sie pausieren, bekommen wir Starvation. Ein Thread kann sehr lange laufen, ohne anzuhalten. Die anderen beiden Threads bekommen möglicherweise nie die CPU und können keinen Fortschritt machen.

Wenn der Scheduler entscheidet, wann die Threads pausieren, kann er jeden Thread jederzeit stoppen. Auf diese Weise bekommen alle drei Threads einen fairen Anteil der CPU und Starvation wird verhindert.

--- 

### F4: Wie würden Sie entscheiden, welcher Thread als nächster läuft?


Als Scheduler würde ich entscheiden, welcher Thread als nächstes läuft, indem ich einen fairen Scheduling-Algorithmus verwende. Ich würde jedem der drei Threads einen kurzen Zeitschlitz nacheinander geben.
Ich wechsle regelmäßig zwischen den Threads, sodass alle drei die gleiche Menge an CPU-Zeit erhalten. Dadurch wird verhindert, dass ein Thread zu lange läuft und Starvation vermieden.

---

### F5: Szenario 1: Stellen Sie sich vor, Sie schreiben einen Chat-Server, der eine Million Nutzer gleichzeitig bedienen muss. Für jeden Nutzer brauchen Sie einen eigenen "Arbeiter" (Thread). Warum würde Ihr Server wahrscheinlich abstürzen, wenn Sie dafür eine Million OS-Threads starten, während er mit einer Million Goroutinen stabil läuft?

Eine Million OS-Threads würde den Server wahrscheinlich zum Absturz bringen, weil jeder Thread viel Speicher benötigt (normalerweise 1–8 MB pro Thread). Dadurch würden schnell Gigabytes an RAM verbraucht und Betriebssystem-Limits erreicht.
Eine Million Goroutinen läuft stabil, weil sie sehr leichtgewichtig sind. Jede Goroutine startet nur mit etwa 2 KB Stack und das Go-Runtime verwaltet sie effizient auf einer kleinen Anzahl echter OS-Threads. Dadurch wird viel weniger Speicher verbraucht und Systemlimits werden vermieden.

--- 

### F6: Szenario 2: In Ihrem Code oben haben Sie eine Goroutine gestartet, die nur wartet. Angenommen, Sie schreiben stattdessen eine Goroutine, die ununterbrochen rechnet (for { i++ }). Warum friert das Hauptprogramm dabei trotzdem nicht komplett ein?

Das Hauptprogramm friert nicht ein, weil Go präemptives Scheduling verwendet. Das bedeutet, dass eine laufende Goroutine automatisch vom Runtime unterbrochen wird, auch wenn sie sich in einer Endlosschleife befindet. Dadurch erhalten andere Goroutinen, einschließlich der main-Funktion, weiterhin CPU-Zeit und können weiter ausgeführt werden.