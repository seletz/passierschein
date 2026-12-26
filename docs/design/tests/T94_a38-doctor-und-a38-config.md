---
render_macros: true
id: 'T94'
titel: 'a38 doctor und a38 config project add nennen einen Ordner für Worktrees, der nicht eingetragen ist'
bereich: 'Betrieb und Release'
lauf: '2.2'
stand: '2026-12-26'
order: 9
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F15, F20]
---
# T94 — a38 doctor und a38 config project add nennen einen Ordner für Worktrees, der nicht eingetragen ist

{{ design_kopf(page) }}

**Form:** Test der Konfiguration und der Befehle im Prozess des Tests, mit Verzeichnissen in einem temporären Verzeichnis.

**Schritte:** Ein Projekt hat den Pfad `<repo>`. Die Fälle:

1. Der Ordner `<repo>__worktrees` existiert und gehört zu keinem Projekt.
2. Der Ordner ist ein Pfad des Projekts, liegt unter einem Pfad oder gehört einem anderen Projekt.
3. Der Ordner fehlt, oder der Name gehört einer Datei.
4. Ein Ordner mit anderem Namen enthält eine Datei `.git`.

**Erwartung:** Nur in 1 nennen `a38 doctor`, `a38 config validate` und `a38 config project add` den Ordner und den fertigen Befehl `a38 config project add-path`. `a38 doctor` zeigt eine Zeile `NOTE`; sie ändert den Exit-Code nicht. `a38` trägt den Ordner in keinem Fall selbst ein.

**Scheitert, wenn:** `a38` einen Ordner selbst einträgt, eine `.git`-Datei auswertet oder den Ordner in 1 nicht nennt.

Belegt: {{ ref("F15") }}, {{ ref("F20") }}.
