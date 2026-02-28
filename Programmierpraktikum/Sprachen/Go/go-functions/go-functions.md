### F1: Mit welchen Werten werden benannte Rückgabewerte initialisiert?

Benannte Rückgabewerte werden beim Funktionsaufruf automatisch mit dem **Zero Value** ihres jeweiligen Datentyps initialisiert  
(z. B. `0`, `""`, `false`, `nil`).

---

### F2: Wann ist es Ihrer Meinung nach sinnvoll, benannte Rückgabewerte zu benutzen? (Dies ist keine technische Frage, sondern eine Stilfrage.)

Benannte Rückgabewerte sind besonders sinnvoll bei:

- kurzen und übersichtlichen Funktionen  
- wenn die Rückgabewerte eine klare **fachliche Bedeutung** haben  
- wenn die Lesbarkeit des Codes dadurch spürbar verbessert wird

---

### F3: Was ist der Unterschied zwischen einer variadischen Funktion und einer Funktion, die einen Slice von Parametern bekommt?

| Variadische Funktion                     | Funktion mit Slice-Parameter              |
|------------------------------------------|--------------------------------------------|
| Kann **beliebig viele** einzelne Argumente eines Typs entgegennehmen | Erwartet **genau einen** Slice dieses Typs |
| `func sum(nums ...int)`                  | `func sum(nums []int)`                     |
| Aufruf: `sum(1, 2, 3, 4)`                | Aufruf: `sum([]int{1, 2, 3, 4})`           |

---

### F4: Welche Vor- oder Nachteile einer Schreibweise gegenüber der anderen fallen Ihnen ein?


**Variadische Schreibweise (`...`)**  
**Vorteile:**

- Natürlicher, leichter lesbarer Aufruf  
- Sehr flexibel beim schnellen Übergeben von Werten  
- Idiomatisch bei vielen Go-Funktionen (fmt.Printf, append, etc.)

**Nachteile:**

- Weniger explizit  
- Umwandlung eines bestehenden Slices erfordert `slice...`

**Slice-Parameter (`[]T`)**  
**Vorteile:**

- Sehr explizit man sieht sofort, dass eine Sammlung erwartet wird  
- Besteht bereits ein Slice → kann direkt übergeben werden (kein `...` nötig)  
- Besser geeignet bei Weitergabe / Strukturierung von bereits gesammelten Daten

**Nachteile:**

- Aufruf mit einzelnen Werten ist umständlicher (`f([]T{a, b, c})`)