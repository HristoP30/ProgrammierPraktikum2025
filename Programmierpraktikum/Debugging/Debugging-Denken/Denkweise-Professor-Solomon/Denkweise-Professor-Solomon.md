## F1: Welche Prinzipien sind für mein Debuggingleben am vielversprechendsten? Warum?
 
**„It's not lost, you are"**
Ich soll systematisch suchen und aufschreiben, was ich schon geprüft habe. Das hilft mir, weil ich sonst planlos an vielen Stellen herumprobiere.
 
**„Think back"**
Wenn das Programm vorher lief, schaue ich in Git nach, was ich zuletzt geändert habe. So wird die Suche viel kleiner.
 
**„You're looking right at it"**
Ich lese meinen Code oft so, wie er gemeint war, und nicht so, wie er wirklich ist. Dann gehe ich ihn Zeile für Zeile durch, schreibe die Werte auf oder erkläre ihn jemandem.
 
---
 
## F2: Welche Prinzipien sind für mich am wenigsten vielversprechend? Warum?
 
**„Remember the three c's" (Comfort, Calmness, Confidence)**
Ruhe ist gut, aber das Prinzip sagt mir nicht, wo ich suchen soll.
 
**„Camouflage effect"**
Ich schreibe kleine Python-Programme. Präprozessor-Makros oder komplizierte Speicherzugriffe gibt es dort nicht. Bei anderen Sprachen wäre das Prinzip wichtiger.
 
**„It wasn't you"**
Bei meinen Übungsprogrammen liegt der Fehler fast immer in meinem Code, nicht in Python oder einer Bibliothek. Das prüfe ich also erst am Ende.
 
---
 
## F3: Bei welcher Gelegenheit spielen zwei Prinzipien gut zusammen?
 
**„Think back" und „Look for domestic drift"**, wenn ein Programm nach einer Änderung plötzlich nicht mehr läuft.
 
1. Mit Git sehe ich, welche Zeilen ich zuletzt geändert habe.
2. Dort suche ich weiter und verfolge den falschen Wert rückwärts bis zu der Stelle, an der er entsteht.
So verbinde ich die letzte Änderung mit einer systematischen Rückverfolgung.