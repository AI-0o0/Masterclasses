# Web reader

This is a separate, static browser reader for the Markdown course. It reads the original files from `../chapters/`; the Markdown course remains the source of truth and is not deleted or replaced.

From the repository root, run:

```powershell
python -m http.server 8080 --bind 0.0.0.0
```

Open `http://localhost:8080/devops-masterclass/web/ (when served from the Masterclasses repo root; use /web/ if you serve from inside devops-masterclass/)` on this computer. On another device connected to the same network, open `http://YOUR-COMPUTER-LAN-IP:8080/devops-masterclass/web/`. Windows Firewall may ask for permission; allow private-network access only. Stop the server with Ctrl+C.
