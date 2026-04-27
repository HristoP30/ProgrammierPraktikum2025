## F1: Lesen Sie in der Dokumentation die Konzepte für Zeitzonen "naive" (naiv) und "aware" (gewahr) nach. Ist Ihr letztes erzeugtes `datetime`-Objekt naiv oder gewahr? Woran können Sie das erkennen?

Ein datetime-Objekt ist naiv, wenn es keine Informationen über Zeitzonen oder Sommerzeit enthält.

Es ist aware, wenn es ein tzinfo-Objekt besitzt, das die Zeit relativ zur UTC einordnet.

Das in Aufgabe 5 erzeugte Objekt (`parsed_time`) ist naiv.