### **F1:** Stellen Sie sich vor, dass eine neue Methode `Print` auf `Employee` definiert wurde. Wie ändert sich die Ausgabe der Testfunktion?

Wenn `Employee` eine eigene `Print`-Methode bekommt, verdeckt sie die von `Person` geerbte Methode.
`e.Print()` ruft dann die neue Methode von `Employee` auf.
`e.Person.Print()` funktioniert weiterhin normal, weil man damit direkt auf die
`Print`-Methode von `Person` zugreift, beide Aufrufe kompilieren ohne Fehler.