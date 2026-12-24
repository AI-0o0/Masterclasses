# Exercise answer: schema drift

Do not map the renamed field by column position or publish the affected batch. Preserve the original payload and schema fingerprint; compare the old and new contract with the source owner, including units, currency, nullability, and version compatibility. A compatibility adapter may proceed only after the owner confirms semantic equivalence and a regression test covers old/new versions. Otherwise quarantine the batch, communicate the impact, and define rollback/replay ownership.
