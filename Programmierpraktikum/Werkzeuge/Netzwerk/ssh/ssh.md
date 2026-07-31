### F1: Was wären mögliche Gründe, wenn sich der `host_key` des entfernten Rechners geändert hat? Nennen Sie zwei Beispiele.
 
- **Der Server wurde neu aufgesetzt.** Bei einer Neuinstallation erzeugt der Server neue Host-Keys. Das Gleiche passiert, wenn hinter dem Namen bzw. der IP-Adresse plötzlich ein anderer Rechner steht.
- **Man-in-the-Middle-Angriff.** Jemand hängt sich zwischen Client und Server und zeigt seinen eigenen Schlüssel, um die Verbindung mitzulesen.
---
 
### F2: Beschreiben Sie kurz, was sich geändert hat.
 
Ich werde nicht mehr nach dem **Passwort meines Kontos auf dem Server** gefragt, sondern nach der **Passphrase meines privaten Schlüssels**.

---
 
### F3: Was hat sich geändert?
 
Die Passphrase gebe ich nur noch **einmal** ein, nämlich beim Hinzufügen des Schlüssels mit `ssh-add`.
 
Danach kann ich mich beliebig oft anmelden, ohne etwas einzugeben. Der Agent hält den entschlüsselten Schlüssel im Arbeitsspeicher und signiert für mich. Die Sicherheit bleibt gleich, weil der Schlüssel weiterhin verschlüsselt auf der Festplatte liegt.