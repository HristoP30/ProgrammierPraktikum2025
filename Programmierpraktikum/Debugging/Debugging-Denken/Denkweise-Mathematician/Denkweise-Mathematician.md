## F1: Ist die Metapher „Defekt = zu beweisendes Theorem" gut gewählt? Warum?

Ja, ich finde die Metapher gut gewählt.

Bei einem Theorem muss ich eine Behauptung beweisen. Die Schritte müssen logisch zusammenhängen und nachvollziehbar sein.

Beim Debuggen ist es ähnlich. Ich stelle eine Hypothese über die Ursache auf. Dann versuche ich, sie mit Beobachtungen und Tests zu bestätigen oder zu widerlegen.

Besonders gut passt die Metapher, weil eine Vermutung in beiden Fällen nicht genügt. Ich muss zeigen, wie der Defekt das Versagen verursacht. Und ich muss zeigen, warum andere Ursachen ausgeschlossen sind.

---

## F2: Welche Ideen aus Abschnitt 6.4 helfen mir beim Debugging? Warum?

**Mason, Burton und Stacey: mitschreiben**
Ideen und Ziele während der Arbeit notieren, dazu ein „innerer Beobachter", der merkt, wann man feststeckt. Das hilft mir, weil ich sonst den Überblick verliere und zu lange an einer Idee festhalte.

**Solow: die Tabelle zu den Methoden**
Er schreibt zu jeder Methode auf, wann man sie benutzt. Für mich wäre das eine kleine Tabelle: print, Debugger, `git bisect`, Tests – und wann welches passt. Die Werkzeuge kenne ich, die Auswahlregel fehlt mir.

---

## F3: Sind Militäranalogie und Hypothesen-Beispiel verständlich? Welches ist besser?

Beide sind verständlich. Besser ist das **Hypothesen-Beispiel**:

1. Es sagt, was jede Ebene tut. Strategie: welche Hypothese verfolge ich. Heuristik: woher kommt eine neue Hypothese. Taktik: wie prüfe ich sie am laufenden Programm.
2. Die Militäranalogie sortiert nur nach Größe und Dauer. Das sagt mir nicht, was ich tun soll.
3. Die Ebene „operativ" passt nicht gut zu „Heuristik". Die Zuordnung wackelt.
