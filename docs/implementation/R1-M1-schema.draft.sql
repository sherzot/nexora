-- ADR-017 / R1-M1 SCHEMA DESIGN ONLY. NOT APPLIED, NOT DEPLOYABLE.
-- Default abort is intentional; no entry-point procedures or login grants exist.
-- After acceptance, implement a separate reviewed dev/nexora/r1-pilot-schema.sql.
BEGIN;
DO $$ BEGIN
 RAISE EXCEPTION 'R1-M1 draft: exact ADR acceptance and completed entry points required';
END $$;
-- Everything below is a reviewable DDL candidate, unreachable in this draft.
DO $$ BEGIN
 IF session_user <> 'postgres' OR current_database() NOT IN
    ('nexora_r0_pilot','nexora_r0_pilot_test') THEN
  RAISE EXCEPTION 'exact existing R1 target required';
 END IF;
END $$;
-- Provisioning manifest must create these collision-checked NOLOGIN owners first:
-- nexora_r1m_security_owner, nexora_r1m_definition_owner, nexora_r1m_runtime_owner.
-- Logins nexora_r1m_admit/admin/test have no table access/owner memberships.
CREATE SCHEMA r1_security AUTHORIZATION nexora_r1m_security_owner;
CREATE SCHEMA r1_definition AUTHORIZATION nexora_r1m_definition_owner;
CREATE SCHEMA r1_runtime AUTHORIZATION nexora_r1m_runtime_owner;
REVOKE ALL ON SCHEMA r1_security,r1_definition,r1_runtime FROM PUBLIC;

SET LOCAL ROLE nexora_r1m_security_owner;
ALTER DEFAULT PRIVILEGES REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC;
CREATE TABLE r1_security.policies (
 operator_id text NOT NULL CHECK(octet_length(operator_id) BETWEEN 1 AND 256),
 workload text NOT NULL CHECK(octet_length(workload) BETWEEN 1 AND 256),
 tenant_id text NOT NULL CHECK(octet_length(tenant_id) BETWEEN 1 AND 256),
 project_id text NOT NULL CHECK(octet_length(project_id) BETWEEN 1 AND 256),
 revision bigint NOT NULL CHECK(revision BETWEEN 1 AND 64),
 basis text NOT NULL CHECK(octet_length(basis) BETWEEN 1 AND 256),
 can_execute boolean NOT NULL DEFAULT false, can_read boolean NOT NULL DEFAULT false,
 can_cancel boolean NOT NULL DEFAULT false, can_admin boolean NOT NULL DEFAULT false,
 approval_required boolean NOT NULL DEFAULT true,
 independent_required boolean NOT NULL DEFAULT true,
 PRIMARY KEY(operator_id,workload,tenant_id,project_id)
);
CREATE TABLE r1_security.bindings (
 operator_id text NOT NULL, workload text NOT NULL, tenant_id text NOT NULL,
 project_id text NOT NULL, parent_run bytea NOT NULL CHECK(octet_length(parent_run)=16),
 execution_config text NOT NULL CHECK(octet_length(execution_config) BETWEEN 1 AND 256),
 parent_projection bytea NOT NULL CHECK(octet_length(parent_projection) BETWEEN 1 AND 8192),
 revision bigint NOT NULL CHECK(revision BETWEEN 1 AND 64),
 enabled boolean NOT NULL DEFAULT false,
 PRIMARY KEY(operator_id,workload,tenant_id,project_id,parent_run),
 FOREIGN KEY(operator_id,workload,tenant_id,project_id)
  REFERENCES r1_security.policies(operator_id,workload,tenant_id,project_id)
);
CREATE TABLE r1_security.sessions (
 operator_id text NOT NULL, workload text NOT NULL, tenant_id text NOT NULL,
 project_id text NOT NULL, generation bytea NOT NULL CHECK(octet_length(generation)=32),
 decision_ref bytea NOT NULL UNIQUE CHECK(octet_length(decision_ref)=32),
 policy_revision bigint NOT NULL CHECK(policy_revision BETWEEN 1 AND 64),
 decision_revision bigint NOT NULL CHECK(decision_revision BETWEEN 1 AND 64),
 active boolean NOT NULL DEFAULT false,
 PRIMARY KEY(operator_id,workload,tenant_id,project_id,generation),
 FOREIGN KEY(operator_id,workload,tenant_id,project_id)
  REFERENCES r1_security.policies(operator_id,workload,tenant_id,project_id)
);
CREATE TABLE r1_security.history (
 sequence bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 kind text NOT NULL CHECK(kind IN ('policy','binding','session')),
 record bytea NOT NULL CHECK(octet_length(record) BETWEEN 1 AND 12288)
);
-- Owner mutation functions must enforce immutable identity, expected-revision CAS,
-- shared dispatch lock order, total 64 admin/source events and append history.
-- These counters are aggregate caps, not per-row revision caps alone.
REVOKE ALL ON ALL TABLES IN SCHEMA r1_security FROM PUBLIC;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA r1_security FROM PUBLIC;
RESET ROLE;

SET LOCAL ROLE nexora_r1m_definition_owner;
ALTER DEFAULT PRIVILEGES REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC;
CREATE TABLE r1_definition.configurations (
 singleton boolean PRIMARY KEY CHECK(singleton),
 configuration_id text NOT NULL UNIQUE CHECK(octet_length(configuration_id) BETWEEN 1 AND 256),
 revision bigint NOT NULL CHECK(revision=1), provider text NOT NULL CHECK(provider='ollama-local'),
 endpoint text NOT NULL CHECK(endpoint='http://127.0.0.1:11434'),
 model text NOT NULL CHECK(model='qwen2.5-coder:1.5b'),
 manifest_digest text NOT NULL CHECK(manifest_digest=
  'd7372fd828518a4d38b1eb196c673c31a85f2ed302b3d1e406c4c2d1b64a0668'),
 input_bytes integer NOT NULL CHECK(input_bytes=4096),
 context_units integer NOT NULL CHECK(context_units=2048),
 output_tokens integer NOT NULL CHECK(output_tokens=256),
 output_bytes integer NOT NULL CHECK(output_bytes=16384),
 deadline_seconds integer NOT NULL CHECK(deadline_seconds=60),
 suitability_ref bytea NOT NULL CHECK(octet_length(suitability_ref)=32)
);
CREATE TABLE r1_definition.fixtures (
 fixture_id text PRIMARY KEY CHECK(fixture_id IN ('marker','copy','extract','label','count')),
 configuration_id text NOT NULL REFERENCES r1_definition.configurations(configuration_id),
 prompt bytea NOT NULL CHECK(octet_length(prompt) BETWEEN 1 AND 4096),
 expected_output bytea NOT NULL CHECK(octet_length(expected_output) BETWEEN 1 AND 16384)
);
CREATE TABLE r1_definition.admission (
 configuration_id text PRIMARY KEY REFERENCES r1_definition.configurations(configuration_id),
 revision bigint NOT NULL CHECK(revision BETWEEN 1 AND 64),
 enabled boolean NOT NULL DEFAULT false
);
-- Config/fixture rows immutable; enabled state changes through owner CAS only.
-- No configuration or fixture seeds are installed by this draft.
REVOKE ALL ON ALL TABLES IN SCHEMA r1_definition FROM PUBLIC;
RESET ROLE;

SET LOCAL ROLE nexora_r1m_runtime_owner;
ALTER DEFAULT PRIVILEGES REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC;
CREATE TABLE r1_runtime.gate (
 singleton boolean PRIMARY KEY CHECK(singleton),
 store_id bytea NOT NULL CHECK(octet_length(store_id)=32),
 generation bytea NOT NULL CHECK(octet_length(generation)=32),
 active_child bytea CHECK(octet_length(active_child)=16),
 frozen boolean NOT NULL DEFAULT true,
 issued integer NOT NULL DEFAULT 0 CHECK(issued BETWEEN 0 AND 100),
 claims integer NOT NULL DEFAULT 0 CHECK(claims BETWEEN 0 AND 10),
 context_reserved integer NOT NULL DEFAULT 0 CHECK(context_reserved=claims*2048),
 output_reserved integer NOT NULL DEFAULT 0 CHECK(output_reserved=claims*256),
 payload_reserved bigint NOT NULL DEFAULT 1048576
  CHECK(payload_reserved=1048576+issued::bigint*65536 AND payload_reserved<=8388608),
 admin_events integer NOT NULL DEFAULT 0 CHECK(admin_events BETWEEN 0 AND 64),
 CHECK(claims<=issued)
);
CREATE TABLE r1_runtime.requests (
 namespace bytea NOT NULL CHECK(octet_length(namespace) BETWEEN 1 AND 1024),
 token bytea NOT NULL CHECK(octet_length(token)=32 AND token<>decode(repeat('00',32),'hex')),
 child_run bytea NOT NULL UNIQUE CHECK(octet_length(child_run)=16),
 parent_run bytea NOT NULL UNIQUE CHECK(octet_length(parent_run)=16),
 operator_id text NOT NULL, workload text NOT NULL, tenant_id text NOT NULL, project_id text NOT NULL,
 parent_projection bytea NOT NULL CHECK(octet_length(parent_projection) BETWEEN 1 AND 8192),
 configuration_id text NOT NULL, fixture_id text NOT NULL,
 canonical_material bytea NOT NULL CHECK(octet_length(canonical_material) BETWEEN 1 AND 16384),
 material_digest bytea NOT NULL CHECK(octet_length(material_digest)=32),
 revision bigint NOT NULL CHECK(revision BETWEEN 1 AND 16),
 lifecycle text NOT NULL CHECK(lifecycle IN ('Created','Queued','Running','Finished')),
 outcome text CHECK(outcome IN ('Succeeded','Failed','Cancelled','TimedOut','Indeterminate')),
 effect text NOT NULL DEFAULT 'not_sent' CHECK(effect IN ('not_sent','may_have_run','response_observed')),
 issued_at timestamptz NOT NULL,
 deadline timestamptz, claim_id bytea UNIQUE CHECK(octet_length(claim_id)=32),
 stop_requested boolean NOT NULL DEFAULT false, stop_cause text CHECK(stop_cause IN ('operator','deadline','revocation','shutdown')),
 stop_at timestamptz,
 result_text bytea CHECK(octet_length(result_text) BETWEEN 1 AND 16384),
 input_tokens bigint CHECK(input_tokens>=0), output_tokens bigint CHECK(output_tokens>=0),
 usage_source text NOT NULL CHECK(usage_source IN ('unknown','provider_observed')),
 event_count integer NOT NULL CHECK(event_count BETWEEN 1 AND 16),
 PRIMARY KEY(namespace,token),
 CHECK((lifecycle='Finished')=(outcome IS NOT NULL)),
 CHECK((lifecycle IN ('Created','Queued')) OR deadline IS NOT NULL),
 CHECK((claim_id IS NULL) OR deadline IS NOT NULL),
 CHECK(lifecycle<>'Running' OR claim_id IS NOT NULL),
 CHECK(claim_id IS NOT NULL OR effect='not_sent'),
 CHECK(effect<>'response_observed' OR claim_id IS NOT NULL),
 CHECK(stop_requested=(stop_cause IS NOT NULL AND stop_at IS NOT NULL)),
 CHECK(usage_source<>'unknown' OR (input_tokens IS NULL AND output_tokens IS NULL)),
 CHECK(outcome IS DISTINCT FROM 'Succeeded' OR
  (claim_id IS NOT NULL AND effect='response_observed' AND result_text IS NOT NULL
   AND input_tokens IS NOT NULL AND output_tokens IS NOT NULL AND output_tokens<=256
   AND usage_source='provider_observed'))
);
CREATE TABLE r1_runtime.events (
 event_id bytea PRIMARY KEY CHECK(octet_length(event_id)=32),
 namespace bytea NOT NULL, token bytea NOT NULL,
 sequence integer NOT NULL CHECK(sequence BETWEEN 1 AND 16),
 kind text NOT NULL CHECK(kind IN ('issued','queued','claimed','stop_requested','finished','reconciled','late_stop')),
 body bytea NOT NULL CHECK(octet_length(body) BETWEEN 1 AND 1024),
 UNIQUE(namespace,token,sequence),
 FOREIGN KEY(namespace,token) REFERENCES r1_runtime.requests(namespace,token)
  DEFERRABLE INITIALLY DEFERRED
);
-- Terminal results stay immutable. Later stop/reconciliation evidence has its own
-- bounded append-only stream; it does not update terminal event_count/revision.
CREATE TABLE r1_runtime.followups (
 event_id bytea PRIMARY KEY CHECK(octet_length(event_id)=32),
 namespace bytea NOT NULL, token bytea NOT NULL,
 sequence integer NOT NULL CHECK(sequence BETWEEN 1 AND 4),
 kind text NOT NULL CHECK(kind IN ('late_stop','reconciled')),
 body bytea NOT NULL CHECK(octet_length(body) BETWEEN 1 AND 1024),
 UNIQUE(namespace,token,sequence),
 FOREIGN KEY(namespace,token) REFERENCES r1_runtime.requests(namespace,token)
);
-- Operational entry points must atomically reserve gate counters, append an event,
-- advance exactly one request revision, and enforce <=64KiB encoded aggregate.
-- A deferred constraint trigger must require event_count=actual count=max sequence,
-- and ensure gate.active_child refers to the one unresolved dispatch globally.
-- No SKIP LOCKED, expired-lease takeover, claim deletion or quota refunds.
CREATE FUNCTION r1_runtime.guard_request() RETURNS trigger
 LANGUAGE plpgsql SET search_path=pg_catalog AS $$
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'R1 deletion denied'; END IF;
 IF NEW.namespace IS DISTINCT FROM OLD.namespace OR NEW.token IS DISTINCT FROM OLD.token
 OR NEW.child_run IS DISTINCT FROM OLD.child_run OR NEW.parent_run IS DISTINCT FROM OLD.parent_run
 OR NEW.operator_id IS DISTINCT FROM OLD.operator_id OR NEW.workload IS DISTINCT FROM OLD.workload
 OR NEW.tenant_id IS DISTINCT FROM OLD.tenant_id OR NEW.project_id IS DISTINCT FROM OLD.project_id
 OR NEW.parent_projection IS DISTINCT FROM OLD.parent_projection
 OR NEW.configuration_id IS DISTINCT FROM OLD.configuration_id OR NEW.fixture_id IS DISTINCT FROM OLD.fixture_id
 OR NEW.canonical_material IS DISTINCT FROM OLD.canonical_material
 OR NEW.material_digest IS DISTINCT FROM OLD.material_digest OR NEW.issued_at IS DISTINCT FROM OLD.issued_at
 OR NEW.revision<>OLD.revision+1 OR NEW.event_count<>OLD.event_count+1 THEN
  RAISE EXCEPTION 'R1 identity/revision immutable';
 END IF;
 IF OLD.claim_id IS NOT NULL AND NEW.claim_id IS DISTINCT FROM OLD.claim_id THEN
  RAISE EXCEPTION 'R1 claim immutable';
 END IF;
 IF OLD.deadline IS NOT NULL AND NEW.deadline IS DISTINCT FROM OLD.deadline THEN
  RAISE EXCEPTION 'R1 deadline immutable';
 END IF;
 IF OLD.stop_requested AND (NOT NEW.stop_requested OR NEW.stop_cause IS DISTINCT FROM OLD.stop_cause OR NEW.stop_at IS DISTINCT FROM OLD.stop_at) THEN
  RAISE EXCEPTION 'R1 stop history immutable';
 END IF;
 IF OLD.lifecycle='Finished' THEN
  RAISE EXCEPTION 'R1 terminal request immutable; late evidence is append-only';
 END IF;
 IF NOT ((OLD.lifecycle='Created' AND NEW.lifecycle IN ('Queued','Finished'))
  OR (OLD.lifecycle='Queued' AND NEW.lifecycle IN ('Running','Finished'))
  OR (OLD.lifecycle='Running' AND NEW.lifecycle IN ('Running','Finished')))
 THEN RAISE EXCEPTION 'R1 lifecycle transition denied'; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER guard_request BEFORE UPDATE OR DELETE ON r1_runtime.requests
 FOR EACH ROW EXECUTE FUNCTION r1_runtime.guard_request();
CREATE FUNCTION r1_runtime.append_only() RETURNS trigger
 LANGUAGE plpgsql SET search_path=pg_catalog AS $$
BEGIN RAISE EXCEPTION 'R1 immutable evidence'; END $$;
CREATE TRIGGER immutable_events BEFORE UPDATE OR DELETE ON r1_runtime.events
 FOR EACH ROW EXECUTE FUNCTION r1_runtime.append_only();
CREATE TRIGGER immutable_followups BEFORE UPDATE OR DELETE ON r1_runtime.followups
 FOR EACH ROW EXECUTE FUNCTION r1_runtime.append_only();
REVOKE ALL ON ALL TABLES IN SCHEMA r1_runtime FROM PUBLIC;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA r1_runtime FROM PUBLIC;
REVOKE ALL ON ALL FUNCTIONS IN SCHEMA r1_runtime FROM PUBLIC;
RESET ROLE;
-- No operational GRANT EXECUTE in this draft. Required completed entry points:
-- r0_runtime.r1_parent(u,g,project,parent_run): owner export after current READ,
--   returns immutable parent attribution and material, no direct cross-owner SELECT.
-- r1_security.{lock_policy,lock_binding,lock_session,open_session,set_policy}:
--   validate trusted kernel-account-derived context; no request-provided identity.
-- r1_definition.{lock_configuration,lock_fixture,set_enabled}:
--   immutable model/fixture qualification and current enable revision.
-- r1_runtime.{issue,admit,claim,finish,request_stop,lookup,recover_unknown}:
--   exact tenant/producer filtering, lock order, duty-bound finalization, atomic
--   event/quota accounting, owner checks and CAS as specified by the contract.
-- All source locks stay until short transaction COMMIT, never across HTTP.
-- SQL-call arguments are adapter-trusted peer observations, not raw wire identity.
-- Unrestricted table/sequence access is never granted to admission/admin/test.
-- Default revokes also need owner-global review to cover late-created helpers.
ROLLBACK;
