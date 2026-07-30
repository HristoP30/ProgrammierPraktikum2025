# Die Methoden des Sherlock Holmes

Grundlage: R. C. Metzger, *Debugging by Thinking*, Kapitel 2 „Sherlock Holmes" (S. 15–31).
Die 10 Kategorien sind auf Deutsch benannt, der englische Originaltitel steht in Klammern.

---

## F1: Sind einige Kategorien für eine Deduktion nicht notwendig? Welche und warum?

Ja. Eine Deduktion braucht nur wahre Fakten und logisch zwingende Schlüsse. Zwei Kategorien gehören für mich nicht dazu:

**Erkläre jemand anderem die Fakten** (State the facts to someone else)
Das ist eine Hilfe für den Kopf, kein logischer Schritt. Ich kann auch allein korrekt schließen. In der Praxis hilft es mir trotzdem sehr (siehe F2).

**In beide Richtungen schließen** (Reason in both directions)
Rückwärts vom Ergebnis zu den Ursachen zu denken ist eine nützliche Technik. Zwingend ist sie nicht: Eine Deduktion bleibt auch dann korrekt, wenn ich nur in eine Richtung schließe.

Notwendig bleiben für mich: beobachten, Fakten sammeln, nicht raten und Alternativen ausschließen.

---

## F2: Welche Kategorien sind für mein Debuggingleben am vielversprechendsten? Warum?

**Sammle Fakten, bevor du Hypothesen bildest** (Gather facts before hypothesizing)
Ich fange oft zu früh an, den Code zu ändern. Erst den Fehler zuverlässig auslösen und die Ein- und Ausgaben ansehen spart mir Zeit.

**Rate nicht** (Don't guess)
Ich denke manchmal „vielleicht hilft das hier". Eine Hypothese muss aber prüfbar sein. Diese Regel passt genau zu meiner Schwäche.

**Erkläre jemand anderem die Fakten** (State the facts to someone else)
Wenn ich mein Problem laut erkläre, merke ich den Fehler oft selbst. Das kostet fast nichts.

---

## F3: Welche Kategorien sind für mich am wenigsten vielversprechend? Warum?

**Nutze fachübergreifendes Wissen** (Use cross-disciplinary knowledge)
Meine Übungsprogramme haben kaum ein Fachgebiet. Die Aufgabe ist vorgegeben, deshalb hilft mir Zusatzwissen selten.

**Achte auf ungewöhnliche Details** (Pay attention to unusual details)
Dafür brauche ich einen Vergleich, was „normal" ist, zum Beispiel eine Spezifikation. Die habe ich meist nicht. In meinen kleinen Programmen ist die falsche Ausgabe außerdem klar zu sehen.

**Achte auf falsche Fährten** (Watch for red herrings)
Bei kleinen Programmen gibt es wenige irreführende Fakten. Ich würde eher anfangen, richtige Beobachtungen ohne Grund zu bezweifeln.

---

## F4: Warum ist „Erkläre jemand anderem die Fakten" noch nützlich?

Neben der Sicht der anderen Person sehe ich vier Gründe:

1. Ich muss meine Gedanken in Worte fassen. Dabei merke ich selbst, wo eine Lücke ist.
2. Ich muss trennen: Was habe ich beobachtet? Was glaube ich nur? Was weiß ich nicht?
3. Reden ist langsamer als Denken. So kann ich keinen Schritt überspringen.
4. Am Ende habe ich eine geordnete Zusammenfassung. Die hilft mir später oder in einem Bugreport.
