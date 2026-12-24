# Chapter 9 lab: offline bundle manifest

Run offline from the course root:

```bash
python labs/ch09-deployment/check.py solutions/ch09/bundle-manifest.json
python -m unittest discover -s labs/ch09-deployment/tests -v
```

The checker reads the manifest, checks listed paths and compares each listed file’s SHA-256 with the recorded value. It flags a few suspicious file names. It cannot find secrets inside a document, check unlisted files or establish who approved the manifest. The sample contains a deployment plan. No application is installed.
