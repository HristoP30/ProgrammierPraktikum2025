### F1: Was ist der wichtigste Unterschied zwischen Copyleft-Lizenzen und freizügigen ("permissive") Lizenzen?

Copyleft-Lizenzen verlangen, dass abgeleitete Werke unter denselben oder kompatiblen Lizenzbedingungen weitergegeben werden (sie wirken "viral"). Freizügige Lizenzen erlauben die Weiterverwendung und Veränderung dagegen, ohne dass das abgeleitete Werk unter derselben Lizenz veröffentlicht werden muss; meist müssen nur die Urheberhinweise erhalten bleiben.

---

### F2: Warum sind manche Creative-Commons-Lizenzen keine Open-Source-Lizenzen?

Manche Creative-Commons-Lizenzen enthalten die Module NC (No Commercial Use) oder ND (No Derivatives) und verbieten so die kommerzielle Nutzung oder das Erstellen abgeleiteter Werke. Das widerspricht der Open-Source-Definition, deshalb sind solche Lizenzen keine Open-Source-Lizenzen.

---

### F3: Was ist der wichtigste Unterschied zwischen der MIT-Lizenz und Public Domain?

Bei der MIT-Lizenz bleiben Urheberrecht und Lizenz erhalten, und es gibt einen Haftungs- und Gewährleistungsausschluss. Bei Public Domain gibt man die Urheberrechte ganz auf; der Nachteil ist, dass dann kein Haftungsausschluss enthalten sein muss.

---

### F4: Wie findet man (üblicherweise) heraus, welche Lizenz eine Open-Source-Bibliothek hat?

Üblicherweise in einer Datei wie LICENSE oder LICENSE.txt im Projektverzeichnis, oft zusätzlich in der README. GitHub zeigt die erkannte Lizenz meist direkt im Repository an.

---

### F5: Welche Open-Source-Lizenz wählen Sie? Warum?

Ich würde die MIT-Lizenz wählen. Sie erlaubt freie Nutzung, Veränderung und Weiterverbreitung, verlangt aber die Beibehaltung der Urheberhinweise, enthält einen Haftungsausschluss und ist mit vielen anderen Projekten kompatibel.

---

### F6: Was müssen Sie bei der Benutzung von XY in den folgenden Fällen beachten? Wann müssten Sie die Lizenz von B ändern, können Sie das, und wollen Sie?

XY referenziert keine Lizenz: Ohne Lizenz gilt das normale Urheberrecht. Der Code darf angesehen, aber nicht verwendet, verändert oder weiterverbreitet werden. XY sollte daher nicht in B verwendet werden.

XY unterliegt der MIT-Lizenz: Sehr freizügig. XY kann in B verwendet werden, solange die Lizenzhinweise erhalten bleiben. Die Lizenz von B muss normalerweise nicht geändert werden.

XY unterliegt der GNU GPLv3-Lizenz: Copyleft. Wenn B auf XY aufbaut und verteilt wird, muss B unter einer kompatiblen GPL-Lizenz veröffentlicht werden; die ursprüngliche MIT-Lizenz müsste also aufgegeben werden. Ob man sie ändern kann, hängt davon ab, ob man alleiniger Urheber ist; bei Beiträgen anderer wäre deren Zustimmung nötig.

XY unterliegt der Apache-Lizenz 2.0: Permissive. XY kann in der Regel verwendet werden, ohne die Lizenz von B zu ändern, allerdings müssen die Lizenz- und Copyright-Hinweise beachtet werden.