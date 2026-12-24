# Run the course checks

Start in `fde-masterclass/`. Use a working copy: the suite recreates the synthetic world and rewrites the sample Chapter 13 report. Keep your own data elsewhere. You need Python with SQLite and Bash. The Windows run used Python 3.13.5. No account or API key is needed.

## Local baseline

In Windows PowerShell with Git for Windows installed at its usual location:

```powershell
python --version
& 'C:\Program Files\Git\bin\bash.exe' scripts/verify.sh
$LASTEXITCODE
```

In Git Bash, Linux or macOS:

```bash
bash scripts/verify.sh
```

The script uses `python` and falls back to `python3` if `python` is absent. For individual chapter commands, substitute `python3` where needed. Allow the local mock API to use loopback. A successful run exits with code 0 and prints `Verification suite completed`. Read any skipped checks separately. A failure stops the script: start with the first failed command and its file name.

## Did I test my own code?

The default run checks the supplied answers. Chapters 23–35 also let you select your own starter. For example, after completing Chapter 27, run these separately in Bash:

```bash
FDE_EXERCISE=27 python -m unittest discover -s labs/ch27-pilot/tests -v
python solutions/ch27/reference.py
```

The first command exercises your function against the cases. The transcript test always checks the reference. The second command should include `empty: no-evidence` and `manual: observe-access`. Explain why the two outcomes differ before moving on.

## Check one transferred file

```bash
python labs/ch09-deployment/check.py solutions/ch09/bundle-manifest.json
python -m unittest discover -s labs/ch09-deployment/tests -v
```

Expect three passing tests. One temporarily copies the manifest and plan, checks a clean copy, changes the copy and confirms that the checker detects the change. A different line ending changes the bytes too. Compare the copy with a trusted original before updating any expected hash.

## Diagrams

The authoring check rendered 66 diagrams in Chrome using Mermaid 11.17.2. The offline suite uses a different path: if it cannot find `mmdc`, it reports the count and skips rendering. To repeat with the [Mermaid CLI](https://github.com/mermaid-js/mermaid-cli), use an isolated development environment with Node and npm. Installation downloads packages and may download a browser.

```bash
npm install -g @mermaid-js/mermaid-cli@11
mmdc --version
python scripts/check-diagrams.py
```

Look for `Diagram check passed` and the diagram count. A browser startup error leaves that check open. Open the diagrams in your own reader too: verify that labels fit and that the arrows match the text.

## What remains outside the suite?

Use the [manual fact-check worksheet](CHECK_YOURSELF.md) for software versions, external systems, policies and reader feedback. A passing run covers only the supplied examples and checks.
