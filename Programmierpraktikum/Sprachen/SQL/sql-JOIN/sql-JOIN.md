### F1: Sehen Sie den Bedarf der LEFT, RIGHT und FULL JOINS, oder können Sie sich vorstellen, lediglich mit dem INNER JOIN auszukommen?

Nein, weil `INNER JOIN` zeigt nur die Zeilen, die in beiden Tabellen zusammenpassen.

`LEFT JOIN` braucht man, wenn man alle Zeilen aus einer Tabelle behalten will.

`FULL JOIN` (mit `UNION` nachgebaut) ist nützlich, wenn man alle Einträge aus beiden Tabellen sehen will, auch wenn sie nicht miteinander verbunden sind.