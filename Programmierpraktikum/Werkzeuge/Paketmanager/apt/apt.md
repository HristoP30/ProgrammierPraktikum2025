### F1: Unterschied zwischen `apt remove` und `apt purge`

`apt remove` deinstalliert das Paket, lässt aber dessen **Konfigurationsdateien** auf dem System liegen. 

`apt purge` entfernt das Paket **inklusive** seiner systemweiten Konfigurationsdateien.

---

### F2: Wann ist `apt remove` sinnvoller?

Wenn man das Paket später eventuell **wieder installieren** möchte und dabei die bisherige **Konfiguration behalten** will. Dann spart man sich das erneute Einrichten, weil die Konfigurationsdateien erhalten bleiben.