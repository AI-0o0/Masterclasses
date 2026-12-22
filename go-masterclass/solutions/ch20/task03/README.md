# Task 3 reference — Tenant boundary review

The reference is the account and transfer repository in [`capstone/ledgerly/internal/repository/postgres`](../../../capstone/ledgerly/internal/repository/postgres). It scopes all reads by organization and applies owner checks for customer reads. The PostgreSQL integration test covers customer access to an account's opening-funding transfer while internal clearing accounts remain hidden.
