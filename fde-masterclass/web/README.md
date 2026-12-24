# FDE course reader

Run this from `fde-masterclass/`:

```powershell
python -m http.server 8080 --bind 127.0.0.1
```

Open [the reader](http://127.0.0.1:8080/web/). Press `/` to search by chapter number or title. Use **Mark complete** at the end of a chapter. Progress and theme stay in this browser. Stop the server with Ctrl+C.

The reader loads trusted Markdown from `chapters/` using Marked 15.0.12 (license in `marked-LICENSE.txt`). Keep `chapters.js` in sync when renaming files. Fonts, Mermaid and syntax highlighting load from external services. Without those services, the text and code remain readable and diagrams appear as source.
