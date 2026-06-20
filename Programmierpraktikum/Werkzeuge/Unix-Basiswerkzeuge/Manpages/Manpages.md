### F1: Schauen Sie sich die Manpages von `find` und von `grep` an. Nicht komplett durchlesen; nur einen Überblick über die Seite bekommen. Wie finden Sie diese Manpages?

Mit `man find` & `man grep`. Beide Manpages sind sehr lang und haben einen riesigen "Options"-Abschnitt. Für einen schnellen Überblick sind sie eher unübersichtlich, weil sehr viele Optionen ohne Beispiele aufgelistet werden. Man muss viel blättern, um das Gesuchte zu finden.

---

### F2: Schauen Sie sich die manpage von wc an. Wie finden Sie im Vergleich zu den vorherigen diese Manpage?

Mit `man wc`. Diese Manpage ist viel kürzer und übersichtlicher, weil `wc` nur wenige Optionen hat. Im Vergleich zu `find` und `grep` findet man die gewünschte Information hier deutlich schneller.

---

### F3: Mit einem der obigen drei Kommandos kann man unter anderem eine reine Liste der Namen aller .md-Dateien im aktuellen Verzeichnis ausgeben, die das Wort "meistens" enthalten. Finden Sie mittels der drei Manpages heraus, wie das geht.

Mit `grep` und der Option `-l`:

```
grep -l "meistens" *.md
```

`-l` (Langname `--files-with-matches`) sorgt dafür, dass nur die Namen der Dateien ausgegeben werden, in denen das Wort vorkommt.

---

### F4: Probieren Sie das für das Kommando `cd` aus. Was haben Sie neues darüber gelernt?

`cd` ist ein Shell-Builtin, daher zeigt `cd --help` (bzw. `help cd`) eine kurze Hilfe direkt aus der Shell. 

Neu gelernt: `cd` hat Optionen wie `-L` und `-P` (Umgang mit symbolischen Links).