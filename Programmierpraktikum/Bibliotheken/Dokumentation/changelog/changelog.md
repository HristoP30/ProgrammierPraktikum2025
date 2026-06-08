### F1: Nennen Sie einen Aspekt, der Ihnen am freezegun-Changelog gut gefällt.

Mir gefällt, dass die Änderungen nach Versionen gruppiert und in umgekehrt chronologischer Reihenfolge stehen. So sieht man sofort, was sich in der neuesten Version geändert hat.

---

### F2: Nennen Sie einen zweiten Aspekt, der verbesserungswürdig wäre.

Die Änderungen sind nicht nach Kategorien wie Added, Changed, Fixed oder Removed gruppiert. Bei längeren Versionseinträgen wird es dadurch unübersichtlicher, und man erkennt schwerer, um welche Art von Änderung es sich handelt.

---

### F3: Warum benutzt Django wohl diese Form (Release Notes pro Version)?

Django ist ein sehr großes, langjähriges Projekt mit vielen Releases. Ein einziges Changelog würde schnell unübersichtlich. Mit separaten Release Notes pro Version lassen sich Änderungen, neue Funktionen, Fehlerbehebungen und Inkompatibilitäten viel ausführlicher beschreiben.

---

### F4: Upgrade von Django 4.1.7 auf 5.0.4: Welche Dateien und Abschnitte müssen Sie studieren, um Probleme zu erkennen?

Ich würde die Release Notes der Versionen zwischen 4.1.7 und 5.0.4 lesen, vor allem die von Django 4.2 und Django 5.0. Wichtig sind dort die Abschnitte Backwards-incompatible changes, Deprecated features und Removed features, da diese Anpassungen an der eigenen Anwendung erfordern können.

---

### F5: Welche Abschnitte brauchen Sie zusätzlich, wenn Sie auch neue Funktionalität nutzen möchten?

Zusätzlich in den Release Notes von 4.2 und 5.0 die Abschnitte zu neuen Funktionen, also "What's new" / "Minor features" / "New features". Diese zeigen, welche neuen Möglichkeiten Django inzwischen bietet.

---

### F6: Inwiefern ist dieses Format bei Django gut? Wäre ein normales Changelog besser?

Für ein so großes und langlebiges Projekt ist das Format sinnvoll: Die Release Notes erlauben ausführliche Erklärungen zu neuen Funktionen, Fehlerbehebungen, Sicherheitsthemen und inkompatiblen Änderungen, also genau das, was man für ein Upgrade braucht. Ein klassisches, knappes Changelog wäre bei dieser Größe zu unübersichtlich. Für kleine Projekte reicht ein normales Changelog, für Django sind ausführliche Release Notes besser.