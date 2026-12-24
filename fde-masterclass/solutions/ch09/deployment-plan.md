# Offline deployment plan — fictional Ledgerly

## Preflight

Confirm target runtime/platform, approved transfer path, operator, service identity, writable directories, certificate policy, log destination, change window, and rollback owner. The bundle contains no credentials or customer data.

## Install and verify

Compare every file hash to the reviewed manifest. Validate non-secret configuration and a secret reference without printing its value. Start in the approved window; check process health, one representative read-only smoke action, logs, and support-bundle redaction. The customer operator accepts evidence.

## Stop and rollback

Stop if hash/runtime/config validation fails, health is green but smoke behavior fails, or logs expose a secret. Roll back to the prior artifact and configuration through the approved procedure, then verify the prior smoke path and notify the owner. Do not perform a data/schema correction without a separately approved recovery plan.

## Optional Azure/Docker extension

Run only in a disposable learner-owned environment. Build or import the image offline, inspect its contents, avoid host-secret mounts, bind services privately, run smoke/rollback checks, and tear down resources. This extension is written and unverified in the authoring environment.
