### F1: Das Befüllen der Tabelle (0, 1, 2-mit-2A, 3, 4)
`0.3849908709526062`

---

### F2: Die Abfrage ohne Index (1, 2-mit-2B, 3, 4)
`0.04099756479263306`

---

### F3: Das Anlegen des Index (1, 2-mit-2C, 3, 4)
`0.2280011773109436`

---

### F4: Die Abfrage mit Index (1, 2-mit-2D, 3, 4)
`0.010983645915985107`

---

### F5: Eine Abfrage, die die Anzahl der Datensätze mit random_number zwischen 500.000 und 600.000 zählt.
`0.03902614116668701`

---

### F6: Eine Abfrage, die beide Spalten verwendet (random_number zwischen 100.000 und 200.000 und category = 'A')
`0.0760003924369812`

---

### F7: Die Ausführungszeit ohne den mehrspaltigen Index
`0.07000565528869629`

---

### F8: Auswertung der Messergebnisse

- Ohne Index (F2): `0.041 s`  
- Mit Index (F4): `0.011 s` → **ca. 3,7× schneller**

**Einflussfaktoren:**
- **Datenmenge**: Bei 1 Million Zeilen ist der Unterschied deutlich erkennbar.
bei kleinen Tabellen ist er vernachlässigbar.