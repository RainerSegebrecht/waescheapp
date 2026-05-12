# Wäsche-App

Eine einfache Haushalts-WebApp zur Koordination des Wäsche-Wegräumens.

## Features

- Registrierung mit Name, E-Mail, Passwort
- **"Neue Wäsche melden"** – 1-Klick, benachrichtigt alle per E-Mail
- **"Ich hab weggeräumt"** – 1-Klick Bestätigung pro Person
- Übersicht: wer hat bereits weggeräumt, wer noch nicht
- Status auch ohne Login abrufbar (`/api/status`)
- Läuft als einzelner OCI-Container, Datenbank über externen Mount

## Stack

| Komponente | Technologie |
|---|---|
| Backend | Go + Chi Router |
| Frontend | React + Bootstrap (Vite) |
| Datenbank | SQLite (Datei-Mount) |
| Mails | SMTP |

---

## Deployment auf Synology NAS

### Voraussetzungen

- Synology NAS mit installiertem **Container Manager** (Docker)
- SSH-Zugang zum NAS aktiviert
- Docker auf dem NAS verfügbar (`docker --version`)

### Schritt 1 – Quellcode auf das NAS übertragen

Den gesamten Projektordner per `scp` auf das NAS kopieren:

```bash
scp -r waescheApp/ benutzer@nas-ip:/volume1/docker/waescheApp
```

Alternativ über die Synology **File Station**: Ordner in `/volume1/docker/` hochladen.

### Schritt 2 – Konfiguration anpassen

Per SSH auf das NAS verbinden:

```bash
ssh benutzer@nas-ip
cd /volume1/docker/waescheApp
```

Die Datei `docker-compose.yml` bearbeiten und folgende Werte setzen:

```yaml
environment:
  APP_SECRET: "hier-einen-langen-zufaelligen-string-eintragen"
  APP_URL: "https://waesche.ihre-domain.de"

  # Optional: SMTP für E-Mail-Benachrichtigungen
  SMTP_HOST: "smtp.beispiel.de"
  SMTP_PORT: "587"
  SMTP_USER: "benutzer@beispiel.de"
  SMTP_PASS: "ihr-passwort"
  SMTP_FROM: "benutzer@beispiel.de"
```

Einen sicheren `APP_SECRET` generieren:

```bash
openssl rand -hex 32
```

> Wenn `SMTP_HOST` leer bleibt, werden E-Mails nur in die Konsole geloggt – die App funktioniert trotzdem vollständig.

### Schritt 3 – Image bauen und Container starten

```bash
docker compose up -d --build
```

Docker lädt beim ersten Durchlauf die nötigen Builder-Images herunter (Go, Node.js) und baut die App vollständig innerhalb des Containers. Das dauert beim ersten Mal einige Minuten. Das fertige Container-Image ist danach ein schlankes Alpine-Image (~20 MB).

Die App ist danach unter `http://nas-ip:8080` erreichbar.

### Schritt 4 – Reverse Proxy für Subdomain einrichten (optional)

Im Synology **Control Panel → Anmeldeportal → Erweitert → Reverse Proxy** einen neuen Eintrag anlegen:

| Feld | Wert |
|---|---|
| Quell-Protokoll | HTTPS |
| Quell-Hostname | `waesche.ihre-domain.de` |
| Quell-Port | 443 |
| Ziel-Protokoll | HTTP |
| Ziel-Hostname | `localhost` |
| Ziel-Port | 8080 |

### Container verwalten

```bash
# Logs anzeigen
docker compose logs -f

# Container stoppen
docker compose down

# Nach Code-Änderungen neu bauen
docker compose up -d --build
```

### Datensicherung

Die Datenbank liegt als einzelne Datei im gemounteten Verzeichnis:

```
/volume1/docker/waescheApp/data/waeshe.db
```

Diese Datei reicht für ein vollständiges Backup der App.

---

## Umgebungsvariablen

| Variable | Beschreibung | Standard |
|---|---|---|
| `APP_SECRET` | Signierschlüssel für Login-Tokens (unbedingt ändern!) | `changeme-...` |
| `APP_URL` | Öffentliche URL der App (für den Link in Benachrichtigungs-Mails) | `http://localhost:3000` |
| `DATA_DIR` | Pfad zur SQLite-Datenbankdatei im Container | `/data` |
| `PORT` | HTTP-Port des Servers | `8080` |
| `SMTP_HOST` | SMTP-Serveradresse | – |
| `SMTP_PORT` | SMTP-Port | `587` |
| `SMTP_USER` | SMTP-Benutzername | – |
| `SMTP_PASS` | SMTP-Passwort | – |
| `SMTP_FROM` | Absender-E-Mail-Adresse | – |

---

## Lokale Entwicklung

```bash
# Backend starten
cd backend
go run ./cmd/server

# Frontend starten (separates Terminal)
cd frontend
npm install
npm run dev   # läuft auf :5173, leitet /api → :8080 weiter
```
