### F1: Was bedeuten die Einträge `__pycache__/` und `*.py[cod]`?

`__pycache__/` ist der Ordner, in dem Python automatisch den kompilierten Bytecode ablegt. Er wird bei Bedarf neu erzeugt und soll deshalb nicht versioniert werden.

`*.py[cod]` passt auf drei kompilierte Python-Dateitypen, nämlich `.pyc`, `.pyo` und `.pyd` (das `[cod]` steht für c, o oder d als letztes Zeichen).

---

### F2: Was bedeuten die Einträge der VS-Code-Vorlage und welche sollten Sie übernehmen?

Die VS-Code-Vorlage enthält folgende Einträge:
 
`.vscode/*` ignoriert alles im Ordner `.vscode`.
 
Die Zeilen mit `!` sind Ausnahmen, die einzelne nützliche Konfigurationsdateien wieder einschließen: `settings.json`, `tasks.json`, `launch.json`, `extensions.json`, Code-Snippets (`*.code-snippets`) und Workspace-Dateien (`*.code-workspace`).
 
`*.vsix` ignoriert verpackte VS-Code-Erweiterungen.
 
Übernehmen sollte man die Zeile `.vscode/*` zusammen mit den Ausnahmen, da so persönliche Einstellungen ignoriert, aber gemeinsam nutzbare Konfigurationsdateien behalten werden.