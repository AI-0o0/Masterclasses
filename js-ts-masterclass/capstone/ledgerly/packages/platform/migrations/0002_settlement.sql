-- Apply as migration owner, never as a serving process.
ALTER TABLE accounts DROP CONSTRAINT accounts_balance_minor_check,
  ADD CHECK (balance_minor BETWEEN -9000000000000000000 AND 9000000000000000000 AND (is_system OR balance_minor >= 0));
CREATE UNIQUE INDEX clearing_currency ON accounts(tenant_id,currency) WHERE is_system;
ALTER TABLE transfers ADD COLUMN route text, ADD COLUMN request_key text,
  ADD FOREIGN KEY(tenant_id,route,request_key) REFERENCES idempotency_records(tenant_id,route,key),
  ADD UNIQUE(tenant_id,route,request_key);
ALTER TABLE transfers ADD CONSTRAINT request_required CHECK(route IS NOT NULL AND request_key IS NOT NULL) NOT VALID;
CREATE TRIGGER transfer_immutable BEFORE UPDATE OR DELETE ON transfers
  FOR EACH ROW EXECUTE FUNCTION reject_immutable_history_change();
ALTER TABLE ledger_postings ADD UNIQUE(tenant_id,transfer_id,side);
CREATE FUNCTION check_transfer_pair() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE t transfers%ROWTYPE;
BEGIN
  IF TG_TABLE_NAME='transfers' THEN t := NEW;
  ELSE SELECT * INTO STRICT t FROM transfers WHERE id=NEW.transfer_id; END IF;
  IF t.status <> 'posted' OR 2 <> (SELECT count(*) FROM ledger_postings p
    WHERE p.transfer_id=t.id AND p.tenant_id=t.tenant_id AND p.currency=t.currency
      AND p.amount_minor=t.amount_minor AND p.account_id=CASE p.side WHEN 'debit' THEN t.from_account_id ELSE t.to_account_id END)
  THEN RAISE EXCEPTION 'invalid transfer pair' USING ERRCODE='23514'; END IF;
  RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER transfer_pair AFTER INSERT ON transfers DEFERRABLE INITIALLY DEFERRED
  FOR EACH ROW EXECUTE FUNCTION check_transfer_pair();
CREATE CONSTRAINT TRIGGER posting_pair AFTER INSERT ON ledger_postings DEFERRABLE INITIALLY DEFERRED
  FOR EACH ROW EXECUTE FUNCTION check_transfer_pair();
ALTER TABLE webhooks ADD UNIQUE(tenant_id,id);
ALTER TABLE outbox_events ADD UNIQUE(tenant_id,id);
ALTER TABLE webhook_deliveries ADD COLUMN tenant_id uuid;
UPDATE webhook_deliveries d SET tenant_id=w.tenant_id FROM webhooks w WHERE d.webhook_id=w.id;
ALTER TABLE webhook_deliveries ALTER COLUMN tenant_id SET NOT NULL,
  ADD FOREIGN KEY(tenant_id,webhook_id) REFERENCES webhooks(tenant_id,id),
  ADD FOREIGN KEY(tenant_id,outbox_event_id) REFERENCES outbox_events(tenant_id,id);

-- Restricted settlement operator: one confirmed external receipt, one journal.
CREATE FUNCTION settle(org uuid, wallet uuid, units bigint, receipt text) RETURNS uuid
LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $$
DECLARE a accounts%ROWTYPE; clearing uuid; journal uuid:=gen_random_uuid(); previous uuid; fingerprint text;
BEGIN
  IF units<=0 OR length(receipt) NOT BETWEEN 8 AND 200 THEN RAISE EXCEPTION 'invalid receipt'; END IF;
  fingerprint:=encode(sha256(convert_to(wallet::text||':'||units,'UTF8')),'hex');
  INSERT INTO idempotency_records(tenant_id,route,key,request_hash) VALUES(org,'settlement',receipt,fingerprint) ON CONFLICT DO NOTHING;
  IF NOT FOUND THEN
    SELECT (response_json->>'transferId')::uuid INTO STRICT previous FROM idempotency_records
      WHERE tenant_id=org AND route='settlement' AND key=receipt AND request_hash=fingerprint;
    RETURN previous;
  END IF;
  SELECT * INTO STRICT a FROM accounts WHERE tenant_id=org AND id=wallet AND NOT is_system AND status='open' FOR UPDATE;
  INSERT INTO accounts(tenant_id,owner_id,currency,is_system,balance_minor) VALUES(org,a.owner_id,a.currency,true,-units)
    ON CONFLICT (tenant_id,currency) WHERE is_system DO UPDATE SET balance_minor=accounts.balance_minor-units, version=accounts.version+1 RETURNING id INTO clearing;
  UPDATE accounts SET balance_minor=balance_minor+units,version=version+1 WHERE id=wallet;
  INSERT INTO transfers(id,tenant_id,from_account_id,to_account_id,currency,amount_minor,status,route,request_key)
    VALUES(journal,org,clearing,wallet,a.currency,units,'posted','settlement',receipt);
  INSERT INTO ledger_postings(id,tenant_id,transfer_id,account_id,currency,side,amount_minor) VALUES
    (journal||':debit',org,journal,clearing,a.currency,'debit',units),(journal||':credit',org,journal,wallet,a.currency,'credit',units);
  INSERT INTO audit_logs(tenant_id,action,subject_id,metadata) VALUES(org,'settlement.confirmed',journal,jsonb_build_object('operator',session_user,'receipt',receipt));
  INSERT INTO outbox_events(id,tenant_id,event_type,payload) VALUES(journal,org,'settlement.confirmed',jsonb_build_object('transferId',journal,'amountMinor',units::text,'currency',a.currency));
  UPDATE idempotency_records SET response_json=jsonb_build_object('transferId',journal),status_code=201 WHERE tenant_id=org AND route='settlement' AND key=receipt;
  RETURN journal;
END $$;
REVOKE EXECUTE ON FUNCTION settle FROM PUBLIC;
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
CREATE ROLE ledger_api NOLOGIN;
CREATE ROLE ledger_worker NOLOGIN;
CREATE ROLE ledger_settlement NOLOGIN;
GRANT EXECUTE ON FUNCTION settle TO ledger_settlement;
GRANT SELECT,INSERT ON organizations,users,memberships,refresh_tokens,transfers,ledger_postings,audit_logs,idempotency_records TO ledger_api;
GRANT SELECT ON accounts TO ledger_api;
GRANT INSERT(tenant_id,owner_id,currency),UPDATE(balance_minor,version) ON accounts TO ledger_api;
GRANT UPDATE(role) ON memberships TO ledger_api;
GRANT UPDATE(revoked_at) ON refresh_tokens TO ledger_api;
GRANT UPDATE(response_json,status_code) ON idempotency_records TO ledger_api;
GRANT INSERT ON outbox_events,webhooks TO ledger_api;
GRANT SELECT(id,created_at) ON webhooks TO ledger_api;
GRANT SELECT ON accounts,ledger_postings,transfers,webhooks TO ledger_worker;
GRANT SELECT,UPDATE ON outbox_events TO ledger_worker;
GRANT SELECT,INSERT,UPDATE ON reconciliation_runs,webhook_deliveries TO ledger_worker;
