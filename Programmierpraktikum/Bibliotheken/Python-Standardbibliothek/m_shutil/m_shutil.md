### F1 (Kopierfunktionen): Fünf Funktionen zum Kopieren und ihre Unterschiede

| Funktion | Unterschied |
|----------|-------------|
| `shutil.copyfile(src, dst, *, follow_symlinks=True)` | Kopiert nur den **Inhalt** der Datei. Keine Berechtigungen, keine Metadaten. `dst` muss ein Dateiname sein, kein Verzeichnis. |
| `shutil.copy(src, dst, *, follow_symlinks=True)` | Kopiert Inhalt **und** die Dateiberechtigungen (mode). `dst` darf auch ein Verzeichnis sein. Keine weiteren Metadaten (z. B. Zeitstempel). |
| `shutil.copy2(src, dst, *, follow_symlinks=True)` | Wie `copy`, kopiert aber **zusätzlich alle Metadaten** wie Zeitstempel (so weit möglich). |
| `shutil.copymode(src, dst, *, follow_symlinks=True)` | Kopiert **nur die Berechtigungen** (mode) von `src` nach `dst`. Der Inhalt bleibt unverändert. |
| `shutil.copytree(src, dst, symlinks=False, ignore=None, copy_function=copy2, ignore_dangling_symlinks=False, dirs_exist_ok=False)` | Kopiert ein **ganzes Verzeichnis** rekursiv mit allen Unterordnern und Dateien. |
