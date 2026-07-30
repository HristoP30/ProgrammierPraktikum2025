# Der Weg des Psychologen

Grundlage: R. C. Metzger, *Debugging by Thinking*, Kapitel 12 (S. 387–413), besonders Abschnitt 12.5.8.

---

## F1: Nützt mir Wissen über menschliches Verhalten beim Debugging?

Ja.

Ein Defekt entsteht durch einen menschlichen Fehler. Wenn ich weiß, wie solche Fehler entstehen, weiß ich besser, wo ich suchen soll.

Dazu kommt ein zweiter Punkt: Auch die Suche selbst ist Denkarbeit. Ich mache dabei ebenfalls Denkfehler. Wenn ich meine eigenen Muster kenne, kann ich dagegen planen.

---

## F2: Welche dieser Fehlerquellen fallen mir bei meiner eigenen Arbeit auf?

**Festhalten an der ersten Hypothese** (hypothesis persistence)
Ich bleibe zu lange bei meiner ersten Idee. Danach suche ich vor allem nach Bestätigung.

**Grenzen des Arbeitsgedächtnisses** (storage limitations)
Ohne Notizen vergesse ich, was ich schon geprüft habe. Ich erinnere mich meist nur an den Anfang und das Ende.

**Falscher Fokus** (misdirected focus)
Ich schaue zuerst auf die interessante Stelle, zum Beispiel den kniffligen Algorithmus. Die langweilige Stelle, etwa das Einlesen der Eingabe, lasse ich aus.

**Zu wenig Daten** (inadequate data)
Ich schließe oft aus einem einzigen Testlauf mit einer Eingabe.

---

## F3: Welche Ansätze fallen mir dazu ein?

**Gegen das Festhalten an der ersten Hypothese**
Ich schreibe zwei oder drei Hypothesen gleichzeitig auf. Zu jeder notiere ich, was dafür und was dagegen spricht. Dann plane ich einen Test, der meine Hypothese widerlegen könnte, nicht bestätigen.

**Gegen die Grenzen des Arbeitsgedächtnisses**
Ich führe ein kurzes Protokoll: geprüft, Ergebnis, noch offen. Das muss nicht schön sein, eine Textdatei genügt.

**Gegen den falschen Fokus**
Ich schreibe zu jeder Stelle dazu, *warum* ich dort suche. Steht als Grund nur „das ist die spannende Stelle", merke ich es sofort.

**Gegen zu wenig Daten**
Ich teste mehrere Eingaben, auch Randfälle wie leere Eingabe oder 0. Außerdem notiere ich, wie viele Fälle ich wirklich probiert habe.
