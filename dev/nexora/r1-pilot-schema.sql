-- ADR-017 implementation candidate; activation requires complete entry points and live verification.
BEGIN;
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
 child_run bytea NOT NULL UNIQUE CHECK(octet_length(child_run)=16 AND child_run<>decode(repeat('00',16),'hex')),
 CHECK(child_run<>parent_run),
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
 CHECK(lifecycle<>'Running' OR deadline IS NOT NULL),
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

-- Narrow parent export retains current R0 READ and never grants execution.
SET LOCAL ROLE nexora_r0p_runtime_owner;
CREATE FUNCTION r0_runtime.r1_parent(u bigint,g bigint,p text,parent bytea) RETURNS jsonb
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;r r0_runtime.runs%ROWTYPE;d record;ass record;pos integer:=8;len integer;fields text[]:=ARRAY[]::text[];j integer;k integer;rev numeric;
BEGIN
 c:=r0_runtime.context(u,g,p,'','',false);
 IF NOT(c->'account'->>'can_read')::boolean THEN RAISE EXCEPTION 'DENIED'; END IF;
 -- NULL requests only the current authenticated namespace, before token lookup.
 IF parent IS NULL THEN RETURN c;END IF;
 IF octet_length(parent)<>16 OR parent=decode(repeat('00',16),'hex') THEN RAISE EXCEPTION 'DENIED';END IF;
 SELECT x.* INTO r FROM r0_runtime.runs x JOIN r0_runtime.requests q
 ON q.namespace=x.namespace AND q.token=x.token
 WHERE x.run_id=parent AND q.project_id=p AND x.namespace=r0_runtime.namespace(c)
 AND q.disposition='Accepted' AND q.run_id=parent AND x.state='Created' AND x.revision=1;
 IF NOT FOUND THEN RAISE EXCEPTION 'DENIED'; END IF;
 -- NXLP0001 is the existing R0 codec: fourteen uint16-prefixed strings,
 -- followed by exactly five positive signed-bigint-compatible uint64 revisions.
 IF octet_length(r.projection)>8192 OR octet_length(r.projection)<8
 OR substring(r.projection FROM 1 FOR 8)<>convert_to('NXLP0001','UTF8') THEN RAISE EXCEPTION 'CONTINUITY';END IF;
 FOR j IN 1..14 LOOP
  IF pos+2>octet_length(r.projection) THEN RAISE EXCEPTION 'CONTINUITY';END IF;
  len:=get_byte(r.projection,pos)*256+get_byte(r.projection,pos+1);
  pos:=pos+2;
  IF len NOT BETWEEN 1 AND 256 OR pos+len>octet_length(r.projection) THEN RAISE EXCEPTION 'CONTINUITY';END IF;
  fields:=array_append(fields,convert_from(substring(r.projection FROM pos+1 FOR len),'UTF8'));
  pos:=pos+len;
  IF j<14 AND fields[j]!~'^[A-Za-z0-9_./:@-]+$' THEN RAISE EXCEPTION 'CONTINUITY';END IF;
 END LOOP;
 IF octet_length(r.projection)-pos<>40 OR fields[14]<>'owner-local-created-only-v1' THEN RAISE EXCEPTION 'CONTINUITY';END IF;
 FOR j IN 0..4 LOOP
  IF get_byte(r.projection,pos+j*8)>127 THEN RAISE EXCEPTION 'CONTINUITY';END IF;
  rev:=0;
  FOR k IN 0..7 LOOP rev:=rev*256+get_byte(r.projection,pos+j*8+k);END LOOP;
  IF rev<=0 OR rev>9223372036854775807 THEN RAISE EXCEPTION 'CONTINUITY';END IF;
 END LOOP;
 IF fields[1] IS DISTINCT FROM c->'account'->>'operator_id'
 OR fields[2] IS DISTINCT FROM c->'account'->>'workload'
 OR fields[3] IS DISTINCT FROM c->'scope'->>'organization_id'
 OR fields[4] IS DISTINCT FROM c->'scope'->>'tenant_id'
 OR fields[5] IS DISTINCT FROM p THEN RAISE EXCEPTION 'DENIED';END IF;
 -- Current source lock order remains account/policy, scope, definition, assignment.
 SELECT * INTO d FROM r0_definition.lock_instance(p,fields[7]);
 SELECT * INTO ass FROM r0_assignment.lock_assignment(p,fields[9]);
 IF d.enabled IS DISTINCT FROM true OR ass.enabled IS DISTINCT FROM true
 OR d.definition_id IS DISTINCT FROM fields[6] OR d.instance_id IS DISTINCT FROM fields[7]
 OR d.configuration IS DISTINCT FROM fields[8] OR ass.task_id IS DISTINCT FROM fields[9]
 OR ass.assignment IS DISTINCT FROM fields[10] OR ass.instance_id IS DISTINCT FROM d.instance_id
 OR ass.configuration IS DISTINCT FROM d.configuration THEN RAISE EXCEPTION 'DENIED';END IF;
 RETURN c||jsonb_build_object('parent_run',encode(r.run_id,'hex'),'parent_projection',encode(r.projection,'hex'));
END $$;
REVOKE ALL ON FUNCTION r0_runtime.r1_parent(bigint,bigint,text,bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION r0_runtime.r1_parent(bigint,bigint,text,bytea) TO nexora_r1m_runtime_owner;
GRANT USAGE ON SCHEMA r0_runtime TO nexora_r1m_runtime_owner;
RESET ROLE;
SET LOCAL ROLE nexora_r0p_security_owner;
GRANT USAGE ON SCHEMA r0_security TO nexora_r1m_security_owner;
GRANT EXECUTE ON FUNCTION r0_security.lock_account(bigint,bigint) TO nexora_r1m_security_owner;
RESET ROLE;
SET LOCAL ROLE nexora_r0p_scope_owner;
GRANT USAGE ON SCHEMA r0_scope TO nexora_r1m_security_owner;
GRANT EXECUTE ON FUNCTION r0_scope.lock_scope(text,text,text) TO nexora_r1m_security_owner;
RESET ROLE;
SET LOCAL ROLE nexora_r1m_security_owner;
CREATE FUNCTION r1_security.context(u bigint,g bigint,p text,action text) RETURNS jsonb
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE a record;s record;q r1_security.policies%ROWTYPE;
BEGIN
 SELECT * INTO a FROM r0_security.lock_account(u,g);
 IF NOT FOUND THEN RAISE EXCEPTION 'DENIED'; END IF;
 SELECT * INTO s FROM r0_scope.lock_scope(a.operator_id,a.workload,p);
 IF NOT FOUND OR NOT s.enabled THEN RAISE EXCEPTION 'DENIED'; END IF;
 SELECT * INTO q FROM r1_security.policies WHERE operator_id=a.operator_id
 AND workload=a.workload AND tenant_id=s.tenant_id AND project_id=p FOR SHARE;
 IF NOT FOUND THEN RAISE EXCEPTION 'DENIED'; END IF;
 IF action='read' THEN
  IF NOT q.can_read OR NOT a.can_read THEN RAISE EXCEPTION 'DENIED';END IF;
 ELSIF action='cancel' THEN
  IF NOT q.can_cancel THEN RAISE EXCEPTION 'DENIED';END IF;
 ELSIF action='admin' THEN
  IF NOT q.can_admin OR NOT a.can_admin OR q.approval_required OR q.independent_required THEN RAISE EXCEPTION 'DENIED';END IF;
 ELSIF action='duty' THEN
  NULL;
 ELSIF action='execute' THEN
  IF NOT q.can_execute OR q.approval_required OR q.independent_required THEN RAISE EXCEPTION 'DENIED';END IF;
 ELSE RAISE EXCEPTION 'DENIED';END IF;
 RETURN jsonb_build_object('account',to_jsonb(a),'scope',to_jsonb(s),'policy',to_jsonb(q));
END $$;
REVOKE ALL ON FUNCTION r1_security.context(bigint,bigint,text,text) FROM PUBLIC;
GRANT USAGE ON SCHEMA r1_security TO nexora_r1m_runtime_owner;
GRANT EXECUTE ON FUNCTION r1_security.context(bigint,bigint,text,text) TO nexora_r1m_runtime_owner;
RESET ROLE;

SET LOCAL ROLE nexora_r1m_security_owner;
CREATE TABLE r1_security.counter(singleton boolean PRIMARY KEY CHECK(singleton),n integer NOT NULL CHECK(n BETWEEN 0 AND 64));
INSERT INTO r1_security.counter VALUES(true,0);
CREATE FUNCTION r1_security.audit() RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog AS $$
DECLARE n bigint;
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'DENIED';END IF;
 IF TG_OP='UPDATE' AND (NEW.operator_id,NEW.workload,NEW.tenant_id,NEW.project_id) IS DISTINCT FROM (OLD.operator_id,OLD.workload,OLD.tenant_id,OLD.project_id) THEN RAISE EXCEPTION 'CONFLICT';END IF;
 IF TG_OP='UPDATE' THEN
  IF TG_TABLE_NAME='sessions' THEN RAISE EXCEPTION 'CONFLICT';
  ELSIF NEW.revision<>OLD.revision+1 THEN RAISE EXCEPTION 'CONFLICT';END IF;
 END IF;
 UPDATE r1_security.counter SET n=r1_security.counter.n+1 WHERE singleton AND r1_security.counter.n<64 RETURNING r1_security.counter.n INTO n;
 IF NOT FOUND THEN RAISE EXCEPTION 'CAPACITY';END IF;
 INSERT INTO r1_security.history(kind,record) VALUES(CASE TG_TABLE_NAME WHEN 'policies' THEN 'policy' WHEN 'bindings' THEN 'binding' ELSE 'session' END,convert_to(to_jsonb(NEW)::text,'UTF8'));
 RETURN NEW;
END $$;
CREATE TRIGGER audit_policy BEFORE INSERT OR UPDATE OR DELETE ON r1_security.policies FOR EACH ROW EXECUTE FUNCTION r1_security.audit();
CREATE TRIGGER audit_binding BEFORE INSERT OR UPDATE OR DELETE ON r1_security.bindings FOR EACH ROW EXECUTE FUNCTION r1_security.audit();
CREATE TRIGGER audit_session BEFORE INSERT OR UPDATE OR DELETE ON r1_security.sessions FOR EACH ROW EXECUTE FUNCTION r1_security.audit();
CREATE FUNCTION r1_security.lock_binding(c jsonb,parent bytea,config text,projection bytea) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE b r1_security.bindings%ROWTYPE;
BEGIN
 SELECT * INTO b FROM r1_security.bindings WHERE operator_id=c->'account'->>'operator_id' AND workload=c->'account'->>'workload' AND tenant_id=c->'scope'->>'tenant_id' AND project_id=c->'scope'->>'project_id' AND parent_run=parent FOR SHARE;
 IF NOT FOUND OR NOT b.enabled OR b.execution_config<>config OR b.parent_projection<>projection THEN RAISE EXCEPTION 'DENIED';END IF;RETURN to_jsonb(b);
END $$;
CREATE FUNCTION r1_security.session(c jsonb,gen bytea,decision bytea DEFAULT NULL) RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
BEGIN
 IF decision IS NOT NULL THEN
  INSERT INTO r1_security.sessions VALUES(c->'account'->>'operator_id',c->'account'->>'workload',c->'scope'->>'tenant_id',c->'scope'->>'project_id',gen,decision,(c->'policy'->>'revision')::bigint,1,true);
 ELSE
  PERFORM 1 FROM r1_security.sessions WHERE operator_id=c->'account'->>'operator_id' AND workload=c->'account'->>'workload' AND tenant_id=c->'scope'->>'tenant_id' AND project_id=c->'scope'->>'project_id' AND generation=gen AND policy_revision=(c->'policy'->>'revision')::bigint AND active FOR SHARE;
  IF NOT FOUND THEN RAISE EXCEPTION 'DENIED';END IF;
 END IF;
END $$;
GRANT EXECUTE ON FUNCTION r1_security.lock_binding(jsonb,bytea,text,bytea),r1_security.session(jsonb,bytea,bytea) TO nexora_r1m_runtime_owner;
RESET ROLE;
SET LOCAL ROLE nexora_r1m_definition_owner;
CREATE FUNCTION r1_definition.lock_fixture(config text,fixture text,prompt_text text) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c r1_definition.configurations%ROWTYPE;a r1_definition.admission%ROWTYPE;f r1_definition.fixtures%ROWTYPE;
BEGIN
 SELECT * INTO c FROM r1_definition.configurations WHERE configuration_id=config FOR SHARE;
 IF NOT FOUND OR c.suitability_ref=decode(repeat('00',32),'hex') THEN RAISE EXCEPTION 'DENIED';END IF;
 SELECT * INTO a FROM r1_definition.admission WHERE configuration_id=config FOR SHARE;
 IF NOT FOUND OR NOT a.enabled THEN RAISE EXCEPTION 'DENIED';END IF;
 SELECT * INTO f FROM r1_definition.fixtures WHERE fixture_id=fixture AND configuration_id=config;
 IF NOT FOUND OR f.prompt<>convert_to(prompt_text,'UTF8') THEN RAISE EXCEPTION 'CONFLICT';END IF;
 RETURN to_jsonb(c)||jsonb_build_object('fixture',fixture,'prompt',prompt_text,'expected',convert_from(f.expected_output,'UTF8'));
END $$;
GRANT USAGE ON SCHEMA r1_definition TO nexora_r1m_runtime_owner;
GRANT EXECUTE ON FUNCTION r1_definition.lock_fixture(text,text,text) TO nexora_r1m_runtime_owner;
RESET ROLE;
SET LOCAL ROLE nexora_r1m_runtime_owner;
CREATE FUNCTION r1_runtime.lp(b bytea) RETURNS bytea LANGUAGE sql IMMUTABLE STRICT SET search_path=pg_catalog AS $$SELECT int4send(octet_length(b))||b$$;
CREATE FUNCTION r1_runtime.ns(c jsonb) RETURNS bytea LANGUAGE sql IMMUTABLE STRICT SET search_path=pg_catalog AS $$SELECT convert_to('NXR1N001','UTF8')||r1_runtime.lp(convert_to('single-local-text-v1','UTF8'))||r1_runtime.lp(convert_to(c->'scope'->>'tenant_id','UTF8'))||r1_runtime.lp(convert_to(c->'account'->>'workload','UTF8'))$$;
CREATE FUNCTION r1_runtime.result(r r1_runtime.requests) RETURNS jsonb LANGUAGE sql STABLE SET search_path=pg_catalog AS $$ SELECT jsonb_build_object('token',encode(r.token,'hex'),'revision',r.revision,'child_run','run_'||encode(r.child_run,'hex'),'parent_run','run_'||encode(r.parent_run,'hex'),'state',r.lifecycle,'outcome',r.outcome,'effect',r.effect,'text',convert_from(r.result_text,'UTF8'),'input_tokens',r.input_tokens,'output_tokens',r.output_tokens,'claim',encode(r.claim_id,'hex'),'deadline',r.deadline,'stop_requested',r.stop_requested,'material',encode(r.canonical_material,'hex'),'text_digest',CASE WHEN r.result_text IS NULL THEN NULL ELSE encode(sha256(r.result_text),'hex') END)$$;
CREATE FUNCTION r1_runtime.event(ns bytea,tok bytea,seq integer,kind_value text) RETURNS void LANGUAGE sql SET search_path=pg_catalog AS $$INSERT INTO r1_runtime.events VALUES(sha256(ns||tok||int4send(seq)),ns,tok,seq,kind_value,convert_to(kind_value,'UTF8'))$$;
CREATE FUNCTION r1_runtime.load(c jsonb,tok bytea) RETURNS r1_runtime.requests LANGUAGE plpgsql SET search_path=pg_catalog AS $$
DECLARE r r1_runtime.requests%ROWTYPE;
BEGIN
 PERFORM 1 FROM r1_runtime.gate WHERE singleton FOR UPDATE;
 SELECT * INTO r FROM r1_runtime.requests WHERE namespace=r1_runtime.ns(c) AND token=tok AND project_id=c->'scope'->>'project_id' FOR UPDATE;
 IF NOT FOUND THEN RAISE EXCEPTION 'DENIED';END IF;RETURN r;
END $$;
CREATE FUNCTION r1_runtime.full_context(u bigint,g bigint,p text,parent bytea,config text,fixture text,prompt_text text,gen bytea) RETURNS jsonb LANGUAGE plpgsql SET search_path=pg_catalog AS $$
DECLARE c jsonb;b jsonb;f jsonb;
BEGIN
 c:=r0_runtime.r1_parent(u,g,p,parent)||r1_security.context(u,g,p,'execute');
 b:=r1_security.lock_binding(c,parent,config,decode(c->>'parent_projection','hex'));
 f:=r1_definition.lock_fixture(config,fixture,prompt_text);
 PERFORM r1_security.session(c,gen,NULL);
 RETURN c||jsonb_build_object('binding',b,'configuration',f);
END $$;
CREATE FUNCTION r1_runtime.material(c jsonb,parent bytea,config text,fixture text,prompt_text text) RETURNS bytea LANGUAGE plpgsql SET search_path=pg_catalog AS $$
DECLARE b bytea:=convert_to('NXR1M001','UTF8');v bytea;
BEGIN
 FOREACH v IN ARRAY ARRAY[convert_to('single-local-text-v1','UTF8'),convert_to(c->'account'->>'operator_id','UTF8'),convert_to(c->'scope'->>'organization_id','UTF8'),convert_to(c->'scope'->>'tenant_id','UTF8'),convert_to(c->'scope'->>'project_id','UTF8'),convert_to(c->'account'->>'workload','UTF8'),parent,decode(c->>'parent_projection','hex'),convert_to(config,'UTF8'),convert_to(c->'configuration'->>'manifest_digest','UTF8'),convert_to(fixture,'UTF8'),convert_to(prompt_text,'UTF8'),convert_to(c->'policy'->>'basis','UTF8')] LOOP b:=b||r1_runtime.lp(v);END LOOP;
 RETURN b||int8send(1)||int8send((c->'binding'->>'revision')::bigint)||int8send(4096)||int8send(2048)||int8send(256)||int8send(16384)||int8send(60);
END $$;
CREATE FUNCTION r1_runtime.initialize(u bigint,g bigint,p text,store bytea,gen bytea) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;gt r1_runtime.gate%ROWTYPE;
BEGIN
 IF store IS NULL OR gen IS NULL OR octet_length(store)<>32 OR octet_length(gen)<>32 OR store=decode(repeat('00',32),'hex') OR gen=decode(repeat('00',32),'hex') THEN RAISE EXCEPTION 'CONTINUITY';END IF;
 c:=r1_security.context(u,g,p,'admin');
 PERFORM r1_security.reserve_revision();
 SELECT * INTO gt FROM r1_runtime.gate WHERE singleton FOR UPDATE;
 IF FOUND THEN
  IF gt.store_id<>store OR gt.generation=gen OR gt.active_child IS NOT NULL THEN RAISE EXCEPTION 'CONTINUITY';END IF;
  UPDATE r1_runtime.gate SET generation=gen,frozen=true,admin_events=admin_events+1 WHERE singleton AND admin_events<64;
  IF NOT FOUND THEN RAISE EXCEPTION 'CAPACITY';END IF;
 ELSE INSERT INTO r1_runtime.gate(singleton,store_id,generation,admin_events) VALUES(true,store,gen,1);END IF;
 RETURN jsonb_build_object('store',encode(store,'hex'),'generation',encode(gen,'hex'),'frozen',true);
END $$;
CREATE FUNCTION r1_runtime.open_session(u bigint,g bigint,p text,store bytea,gen bytea,decision bytea) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;gt r1_runtime.gate%ROWTYPE;
BEGIN
 c:=r1_security.context(u,g,p,'admin');PERFORM r1_security.session(c,gen,decision);
 SELECT * INTO gt FROM r1_runtime.gate WHERE singleton FOR UPDATE;
 IF NOT FOUND OR gt.store_id<>store OR gt.generation<>gen OR gt.active_child IS NOT NULL THEN RAISE EXCEPTION 'CONTINUITY';END IF;
 UPDATE r1_runtime.gate SET frozen=false WHERE singleton;
 RETURN jsonb_build_object('generation',encode(gen,'hex'),'opened',true);
END $$;
CREATE FUNCTION r1_runtime.preview(u bigint,g bigint,p text,parent bytea,config text,fixture text,prompt_text text,gen bytea) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;
BEGIN
 c:=r1_runtime.full_context(u,g,p,parent,config,fixture,prompt_text,gen);
 PERFORM r1_security.context(u,g,p,'read');
 RETURN jsonb_build_object('material',encode(r1_runtime.material(c,parent,config,fixture,prompt_text),'hex'));
END $$;
CREATE FUNCTION r1_runtime.issue(u bigint,g bigint,p text,parent bytea,config text,fixture text,prompt_text text,tok bytea,child bytea,store bytea,gen bytea) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;gt r1_runtime.gate%ROWTYPE;r r1_runtime.requests%ROWTYPE;mat bytea;ns bytea;
BEGIN
 c:=r1_runtime.full_context(u,g,p,parent,config,fixture,prompt_text,gen);PERFORM r1_security.context(u,g,p,'read');
 SELECT * INTO gt FROM r1_runtime.gate WHERE singleton FOR UPDATE;
 IF NOT FOUND OR gt.store_id<>store OR gt.generation<>gen THEN RAISE EXCEPTION 'CONTINUITY';END IF;
 IF gt.frozen THEN RAISE EXCEPTION 'UNKNOWN';END IF;
 IF gt.issued>=100 THEN RAISE EXCEPTION 'CAPACITY';END IF;
 IF EXISTS(SELECT 1 FROM r1_runtime.requests WHERE parent_run=parent) THEN RAISE EXCEPTION 'CONFLICT';END IF;
 ns:=r1_runtime.ns(c);mat:=r1_runtime.material(c,parent,config,fixture,prompt_text);
 INSERT INTO r1_runtime.requests(namespace,token,child_run,parent_run,operator_id,workload,tenant_id,project_id,parent_projection,configuration_id,fixture_id,canonical_material,material_digest,revision,lifecycle,issued_at,usage_source,event_count)
 VALUES(ns,tok,child,parent,c->'account'->>'operator_id',c->'account'->>'workload',c->'scope'->>'tenant_id',p,decode(c->>'parent_projection','hex'),config,fixture,mat,sha256(mat),1,'Created',clock_timestamp(),'unknown',1) RETURNING * INTO r;
 UPDATE r1_runtime.gate SET issued=issued+1,payload_reserved=payload_reserved+65536 WHERE singleton;
 PERFORM r1_runtime.event(ns,tok,1,'issued');RETURN r1_runtime.result(r);
END $$;
CREATE FUNCTION r1_runtime.lookup(u bigint,g bigint,p text,tok bytea) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;r r1_runtime.requests%ROWTYPE;
BEGIN c:=r1_security.context(u,g,p,'read');r:=r1_runtime.load(c,tok);RETURN r1_runtime.result(r);END $$;
CREATE FUNCTION r1_runtime.check_material(u bigint,g bigint,p text,tok bytea,parent bytea,config text,fixture text,prompt_text text) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;r r1_runtime.requests%ROWTYPE;f jsonb;
BEGIN
 c:=r1_security.context(u,g,p,'read');r:=r1_runtime.load(c,tok);
 -- Full immutable fixture bytes are compared; binding/config drift is separately
 -- revalidated by admit/claim and cannot silently rewrite retained identity.
 IF r.parent_run<>parent OR r.configuration_id<>config OR r.fixture_id<>fixture THEN RAISE EXCEPTION 'CONFLICT';END IF;
 f:=r1_definition.fixture_view(fixture);
 IF f->>'prompt' IS DISTINCT FROM prompt_text THEN RAISE EXCEPTION 'CONFLICT';END IF;
 RETURN r1_runtime.result(r);
END $$;

RESET ROLE;
SET LOCAL ROLE nexora_r1m_definition_owner;
CREATE FUNCTION r1_definition.fixture_view(f text) RETURNS jsonb LANGUAGE sql SECURITY DEFINER SET search_path=pg_catalog AS $$SELECT jsonb_build_object('prompt',convert_from(prompt,'UTF8'),'expected',convert_from(expected_output,'UTF8')) FROM r1_definition.fixtures WHERE fixture_id=f$$;
GRANT EXECUTE ON FUNCTION r1_definition.fixture_view(text) TO nexora_r1m_runtime_owner;
SET LOCAL ROLE nexora_r1m_runtime_owner;
CREATE FUNCTION r1_runtime.advance(u bigint,g bigint,p text,tok bytea,store bytea,gen bytea,claiming boolean) RETURNS jsonb LANGUAGE plpgsql SET search_path=pg_catalog AS $$
DECLARE c jsonb;r r1_runtime.requests%ROWTYPE;gt r1_runtime.gate%ROWTYPE;f jsonb;cl bytea;
BEGIN
 c:=r0_runtime.r1_parent(u,g,p,NULL);
 SELECT * INTO r FROM r1_runtime.requests WHERE token=tok AND namespace=r1_runtime.ns(c) AND project_id=p;
 IF NOT FOUND THEN RAISE EXCEPTION 'DENIED';END IF;
 f:=r1_definition.fixture_view(r.fixture_id);
 c:=r1_runtime.full_context(u,g,p,r.parent_run,r.configuration_id,r.fixture_id,f->>'prompt',gen);
 r:=r1_runtime.load(c,tok);
 SELECT * INTO gt FROM r1_runtime.gate WHERE singleton;
 IF gt.store_id<>store OR gt.generation<>gen THEN RAISE EXCEPTION 'CONTINUITY';END IF;
 IF r.lifecycle='Finished' OR r.claim_id IS NOT NULL THEN RETURN r1_runtime.result(r)||jsonb_build_object('replay',true);END IF;
 IF gt.frozen THEN RAISE EXCEPTION 'UNKNOWN';END IF;
 IF r.stop_requested THEN RAISE EXCEPTION 'DENIED';END IF;
 IF gt.active_child IS NOT NULL AND gt.active_child<>r.child_run THEN RAISE EXCEPTION 'BUSY';END IF;
 IF r.canonical_material<>r1_runtime.material(c,r.parent_run,r.configuration_id,r.fixture_id,f->>'prompt') THEN RAISE EXCEPTION 'CONFLICT';END IF;
 IF claiming THEN
  IF r.lifecycle<>'Queued' OR r.deadline<=clock_timestamp() THEN RAISE EXCEPTION 'DENIED';END IF;
  IF gt.claims>=10 THEN RAISE EXCEPTION 'CAPACITY';END IF;
  cl:=sha256(r.child_run||tok||gen);
  UPDATE r1_runtime.requests SET lifecycle='Running',claim_id=cl,effect='may_have_run',revision=revision+1,event_count=event_count+1 WHERE namespace=r.namespace AND token=tok RETURNING * INTO r;
  UPDATE r1_runtime.gate SET claims=claims+1,context_reserved=context_reserved+2048,output_reserved=output_reserved+256,active_child=r.child_run WHERE singleton;
  PERFORM r1_runtime.event(r.namespace,tok,r.event_count,'claimed');
 ELSE
  IF r.lifecycle='Queued' THEN RETURN r1_runtime.result(r)||jsonb_build_object('replay',true);END IF;
  UPDATE r1_runtime.requests SET lifecycle='Queued',deadline=transaction_timestamp()+interval '60 seconds',revision=revision+1,event_count=event_count+1 WHERE namespace=r.namespace AND token=tok RETURNING * INTO r;
  UPDATE r1_runtime.gate SET active_child=r.child_run WHERE singleton;
  PERFORM r1_runtime.event(r.namespace,tok,r.event_count,'queued');
 END IF;
 RETURN r1_runtime.result(r)||jsonb_build_object('generation',encode(gen,'hex'),'replay',false);
END $$;
CREATE FUNCTION r1_runtime.control(u bigint,g bigint,p text,tok bytea,gen bytea) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;r r1_runtime.requests%ROWTYPE;f jsonb;message text;
BEGIN
 -- Scope-only owner export resolves the namespace before any token disclosure.
 -- It also holds account/policy then scope locks, before parent source locks.
 c:=r0_runtime.r1_parent(u,g,p,NULL);
 SELECT * INTO r FROM r1_runtime.requests WHERE namespace=r1_runtime.ns(c) AND token=tok AND project_id=p;
 IF NOT FOUND OR r.claim_id IS NULL THEN RAISE EXCEPTION 'DENIED';END IF;
 IF gen IS NULL OR octet_length(gen)<>32 THEN RAISE EXCEPTION 'DENIED';END IF;
 f:=r1_definition.fixture_view(r.fixture_id);
 BEGIN
  c:=r1_runtime.full_context(u,g,p,r.parent_run,r.configuration_id,r.fixture_id,f->>'prompt',gen);
 EXCEPTION WHEN SQLSTATE 'P0001' THEN
  GET STACKED DIAGNOSTICS message=MESSAGE_TEXT;
  IF message IN ('DENIED','CONFLICT') THEN RETURN jsonb_build_object('stop_requested',true);END IF;
  RAISE;
 END;
 r:=r1_runtime.load(c,tok);
 RETURN jsonb_build_object('stop_requested',r.stop_requested OR r.lifecycle='Finished' OR
  EXISTS(SELECT 1 FROM r1_runtime.gate WHERE singleton AND (generation<>gen OR frozen)));
END $$;
CREATE FUNCTION r1_runtime.admit(u bigint,g bigint,p text,tok bytea,store bytea,gen bytea) RETURNS jsonb LANGUAGE sql SECURITY DEFINER SET search_path=pg_catalog AS $$SELECT r1_runtime.advance(u,g,p,tok,store,gen,false)$$;
CREATE FUNCTION r1_runtime.claim(u bigint,g bigint,p text,tok bytea,store bytea,gen bytea) RETURNS jsonb LANGUAGE sql SECURITY DEFINER SET search_path=pg_catalog AS $$SELECT r1_runtime.advance(u,g,p,tok,store,gen,true)$$;
CREATE FUNCTION r1_runtime.request_stop(u bigint,g bigint,p text,tok bytea,cause text) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;r r1_runtime.requests%ROWTYPE;seq integer;
BEGIN
 IF cause NOT IN ('operator','deadline','revocation','shutdown') THEN RAISE EXCEPTION 'DENIED';END IF;
 c:=r1_security.context(u,g,p,'cancel');r:=r1_runtime.load(c,tok);
 IF r.lifecycle='Finished' THEN
  SELECT coalesce(max(sequence),0)+1 INTO seq FROM r1_runtime.followups WHERE namespace=r.namespace AND token=tok;
  IF seq>4 THEN RAISE EXCEPTION 'CAPACITY';END IF;
  INSERT INTO r1_runtime.followups VALUES(sha256(r.namespace||tok||int4send(seq)||convert_to('late','UTF8')),r.namespace,tok,seq,'late_stop',convert_to(cause,'UTF8'));
 ELSIF NOT r.stop_requested THEN
  UPDATE r1_runtime.requests SET stop_requested=true,stop_cause=cause,stop_at=clock_timestamp(),
  lifecycle=CASE WHEN claim_id IS NULL THEN 'Finished' ELSE lifecycle END,
  outcome=CASE WHEN claim_id IS NULL THEN 'Cancelled' ELSE NULL END,
  revision=revision+1,event_count=event_count+1 WHERE namespace=r.namespace AND token=tok RETURNING * INTO r;
  PERFORM r1_runtime.event(r.namespace,tok,r.event_count,'stop_requested');
  IF r.claim_id IS NULL THEN UPDATE r1_runtime.gate SET active_child=NULL WHERE singleton AND active_child=r.child_run;END IF;
 END IF;
 RETURN r1_runtime.result(r)-'text';
END $$;
CREATE FUNCTION r1_runtime.finish(u bigint,g bigint,p text,tok bytea,cl bytea,outcome_value text,effect_value text,result_value text,input_count bigint,output_count bigint,store bytea) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;r r1_runtime.requests%ROWTYPE;gt r1_runtime.gate%ROWTYPE;
BEGIN
 c:=r1_security.context(u,g,p,'duty');r:=r1_runtime.load(c,tok);
 SELECT * INTO gt FROM r1_runtime.gate WHERE singleton;
 IF gt.store_id<>store THEN RAISE EXCEPTION 'CONTINUITY';END IF;
 IF r.claim_id IS NULL OR r.claim_id<>cl THEN RAISE EXCEPTION 'DENIED';END IF;
 IF r.lifecycle='Finished' THEN RETURN r1_runtime.result(r)-'text';END IF;
 IF r.stop_requested AND outcome_value='Succeeded' THEN outcome_value:=CASE WHEN r.stop_cause='deadline' THEN 'TimedOut' ELSE 'Cancelled' END;END IF;
 IF r.deadline<=clock_timestamp() AND outcome_value='Succeeded' THEN outcome_value:='TimedOut';END IF;
 IF outcome_value='Succeeded' AND btrim(result_value) IS DISTINCT FROM (r1_definition.fixture_view(r.fixture_id)->>'expected') THEN outcome_value:='Failed';END IF;
 UPDATE r1_runtime.requests SET lifecycle='Finished',outcome=outcome_value,effect=effect_value,
 result_text=CASE WHEN result_value IS NOT NULL AND octet_length(result_value)>0 THEN convert_to(result_value,'UTF8') ELSE NULL END,
 input_tokens=input_count,output_tokens=output_count,
 usage_source=CASE WHEN input_count IS NULL AND output_count IS NULL THEN 'unknown' ELSE 'provider_observed' END,
 revision=revision+1,event_count=event_count+1 WHERE namespace=r.namespace AND token=tok RETURNING * INTO r;
 PERFORM r1_runtime.event(r.namespace,tok,r.event_count,'finished');
 UPDATE r1_runtime.gate SET active_child=CASE WHEN effect_value='may_have_run' THEN active_child ELSE NULL END,frozen=CASE WHEN effect_value='may_have_run' THEN true ELSE frozen END WHERE singleton;
 RETURN r1_runtime.result(r)-'text';
END $$;
CREATE FUNCTION r1_runtime.recover_unknown(u bigint,g bigint,p text,tok bytea,store bytea) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;r r1_runtime.requests%ROWTYPE;
BEGIN
 c:=r1_security.context(u,g,p,'admin');r:=r1_runtime.load(c,tok);
 IF NOT EXISTS(SELECT 1 FROM r1_runtime.gate WHERE singleton AND store_id=store) THEN RAISE EXCEPTION 'CONTINUITY';END IF;
 UPDATE r1_runtime.gate SET frozen=true WHERE singleton;
 IF r.lifecycle='Finished' THEN RETURN r1_runtime.result(r)-'text';END IF;
 UPDATE r1_runtime.requests SET lifecycle='Finished',outcome='Indeterminate',revision=revision+1,event_count=event_count+1 WHERE namespace=r.namespace AND token=tok RETURNING * INTO r;
 PERFORM r1_runtime.event(r.namespace,tok,r.event_count,'reconciled');
 RETURN r1_runtime.result(r)-'text';
END $$;
CREATE FUNCTION r1_runtime.inventory(u bigint,g bigint,p text,store bytea) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;gt r1_runtime.gate%ROWTYPE;items jsonb;
BEGIN
 c:=r1_security.context(u,g,p,'read');SELECT * INTO gt FROM r1_runtime.gate WHERE singleton FOR SHARE;
 IF NOT FOUND THEN
  IF EXISTS(SELECT 1 FROM r1_runtime.requests) THEN RAISE EXCEPTION 'CONTINUITY';END IF;
  RETURN jsonb_build_object('store','','generation','','frozen',true,'issued',0,'claims',0,'requests','[]'::jsonb);
 END IF;
 IF gt.store_id<>store THEN RAISE EXCEPTION 'CONTINUITY';END IF;
 SELECT coalesce(jsonb_agg(r1_runtime.result(q)||jsonb_build_object('revision',q.revision) ORDER BY q.token),'[]'::jsonb) INTO items FROM r1_runtime.requests q WHERE q.namespace=r1_runtime.ns(c) AND q.project_id=p;
 RETURN jsonb_build_object('store',encode(gt.store_id,'hex'),'generation',encode(gt.generation,'hex'),'frozen',gt.frozen,'issued',gt.issued,'claims',gt.claims,'requests',items);
END $$;

RESET ROLE;
SET LOCAL ROLE nexora_r1m_security_owner;
CREATE FUNCTION r1_security.reserve_revision() RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
BEGIN UPDATE r1_security.counter SET n=n+1 WHERE singleton AND n<64;IF NOT FOUND THEN RAISE EXCEPTION 'CAPACITY';END IF;END $$;
GRANT EXECUTE ON FUNCTION r1_security.reserve_revision() TO nexora_r1m_definition_owner,nexora_r1m_runtime_owner;
GRANT USAGE ON SCHEMA r1_security TO nexora_r1m_definition_owner;
CREATE FUNCTION r1_security.set_policy(u bigint,g bigint,p text,expected bigint,execute_allowed boolean,read_allowed boolean,cancel_allowed boolean,admin_allowed boolean,approval boolean,independent boolean) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;q r1_security.policies%ROWTYPE;
BEGIN
 c:=r1_security.context(u,g,p,'admin');
 UPDATE r1_security.policies SET revision=revision+1,can_execute=execute_allowed,can_read=read_allowed,can_cancel=cancel_allowed,can_admin=admin_allowed,approval_required=approval,independent_required=independent
 WHERE operator_id=c->'account'->>'operator_id' AND workload=c->'account'->>'workload' AND tenant_id=c->'scope'->>'tenant_id' AND project_id=p AND revision=expected RETURNING * INTO q;
 IF NOT FOUND THEN RAISE EXCEPTION 'CONFLICT';END IF;RETURN to_jsonb(q);
END $$;
REVOKE ALL ON ALL FUNCTIONS IN SCHEMA r1_security FROM PUBLIC;
CREATE FUNCTION r1_security.immutable_history() RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog AS $$BEGIN RAISE EXCEPTION 'DENIED';END $$;
CREATE TRIGGER immutable_history BEFORE UPDATE OR DELETE ON r1_security.history FOR EACH ROW EXECUTE FUNCTION r1_security.immutable_history();
RESET ROLE;
SET LOCAL ROLE nexora_r1m_definition_owner;
CREATE TABLE r1_definition.history(sequence bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,kind text NOT NULL,record bytea NOT NULL CHECK(octet_length(record) BETWEEN 1 AND 8192));
CREATE FUNCTION r1_definition.immutable_history() RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog AS $$BEGIN RAISE EXCEPTION 'DENIED';END $$;
CREATE TRIGGER immutable_history BEFORE UPDATE OR DELETE ON r1_definition.history FOR EACH ROW EXECUTE FUNCTION r1_definition.immutable_history();
CREATE FUNCTION r1_definition.guard_definition() RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog AS $$
BEGIN
 IF TG_OP='DELETE' OR (TG_OP='UPDATE' AND TG_TABLE_NAME<>'admission') THEN RAISE EXCEPTION 'DENIED';END IF;
 IF TG_OP='UPDATE' THEN
  IF NEW.configuration_id<>OLD.configuration_id OR NEW.revision<>OLD.revision+1 THEN RAISE EXCEPTION 'CONFLICT';END IF;
 END IF;
 PERFORM r1_security.reserve_revision();
 INSERT INTO r1_definition.history(kind,record) VALUES(TG_TABLE_NAME,convert_to(to_jsonb(NEW)::text,'UTF8'));RETURN NEW;
END $$;
CREATE TRIGGER configuration_immutable BEFORE INSERT OR UPDATE OR DELETE ON r1_definition.configurations FOR EACH ROW EXECUTE FUNCTION r1_definition.guard_definition();
CREATE TRIGGER fixture_immutable BEFORE INSERT OR UPDATE OR DELETE ON r1_definition.fixtures FOR EACH ROW EXECUTE FUNCTION r1_definition.guard_definition();
CREATE TRIGGER admission_revision BEFORE INSERT OR UPDATE OR DELETE ON r1_definition.admission FOR EACH ROW EXECUTE FUNCTION r1_definition.guard_definition();
CREATE FUNCTION r1_definition.set_enabled(u bigint,g bigint,p text,config text,expected bigint,value boolean) RETURNS bigint LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE rev bigint;
BEGIN
 PERFORM r1_security.context(u,g,p,'admin');
 UPDATE r1_definition.admission SET revision=revision+1,enabled=value WHERE configuration_id=config AND revision=expected RETURNING revision INTO rev;
 IF NOT FOUND THEN RAISE EXCEPTION 'CONFLICT';END IF;RETURN rev;
END $$;
REVOKE ALL ON ALL FUNCTIONS IN SCHEMA r1_definition FROM PUBLIC;
RESET ROLE;
-- Guards run as their owning entrypoint role, with no direct login table grants.
SET LOCAL ROLE nexora_r1m_runtime_owner;
CREATE FUNCTION r1_runtime.integrity() RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE q r1_runtime.requests%ROWTYPE;n integer;mx integer;bytes bigint;gt r1_runtime.gate%ROWTYPE;
BEGIN
 SELECT * INTO gt FROM r1_runtime.gate WHERE singleton;
 IF NOT FOUND THEN RETURN NULL;END IF;
 IF gt.issued<>(SELECT count(*) FROM r1_runtime.requests) OR gt.claims<>(SELECT count(*) FROM r1_runtime.requests WHERE claim_id IS NOT NULL) THEN RAISE EXCEPTION 'CONTINUITY';END IF;
 IF gt.active_child IS NOT NULL AND NOT EXISTS(SELECT 1 FROM r1_runtime.requests WHERE child_run=gt.active_child AND (lifecycle IN ('Queued','Running') OR effect='may_have_run')) THEN RAISE EXCEPTION 'CONTINUITY';END IF;
 FOR q IN SELECT * FROM r1_runtime.requests LOOP
  SELECT count(*),coalesce(max(sequence),0) INTO n,mx FROM r1_runtime.events WHERE namespace=q.namespace AND token=q.token;
  IF n<>q.event_count OR mx<>n THEN RAISE EXCEPTION 'CONTINUITY';END IF;
  SELECT octet_length(q.canonical_material)+octet_length(q.parent_projection)+coalesce(octet_length(q.result_text),0)+coalesce(sum(octet_length(e.body)),0)+4096 INTO bytes FROM r1_runtime.events e WHERE e.namespace=q.namespace AND e.token=q.token;
  bytes:=bytes+(SELECT coalesce(sum(octet_length(body)),0) FROM r1_runtime.followups WHERE namespace=q.namespace AND token=q.token);
  IF bytes>65536 THEN RAISE EXCEPTION 'CAPACITY';END IF;
  IF q.lifecycle IN ('Queued','Running') AND gt.active_child IS DISTINCT FROM q.child_run THEN RAISE EXCEPTION 'CONTINUITY';END IF;
 END LOOP;
 RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER integrity_request AFTER INSERT OR UPDATE ON r1_runtime.requests DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION r1_runtime.integrity();
CREATE CONSTRAINT TRIGGER integrity_event AFTER INSERT ON r1_runtime.events DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION r1_runtime.integrity();
CREATE CONSTRAINT TRIGGER integrity_gate AFTER INSERT OR UPDATE ON r1_runtime.gate DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION r1_runtime.integrity();
CREATE CONSTRAINT TRIGGER integrity_followup AFTER INSERT ON r1_runtime.followups DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION r1_runtime.integrity();
REVOKE ALL ON ALL FUNCTIONS IN SCHEMA r1_runtime FROM PUBLIC;
GRANT USAGE ON SCHEMA r1_runtime TO nexora_r1m_admit,nexora_r1m_admin,nexora_r1m_test;
GRANT EXECUTE ON FUNCTION r1_runtime.initialize(bigint,bigint,text,bytea,bytea),r1_runtime.open_session(bigint,bigint,text,bytea,bytea,bytea),r1_runtime.recover_unknown(bigint,bigint,text,bytea,bytea) TO nexora_r1m_admin;
GRANT EXECUTE ON FUNCTION r1_runtime.issue(bigint,bigint,text,bytea,text,text,text,bytea,bytea,bytea,bytea),r1_runtime.admit(bigint,bigint,text,bytea,bytea,bytea),r1_runtime.claim(bigint,bigint,text,bytea,bytea,bytea),r1_runtime.check_material(bigint,bigint,text,bytea,bytea,text,text,text),r1_runtime.lookup(bigint,bigint,text,bytea),r1_runtime.request_stop(bigint,bigint,text,bytea,text),r1_runtime.finish(bigint,bigint,text,bytea,bytea,text,text,text,bigint,bigint,bytea),r1_runtime.inventory(bigint,bigint,text,bytea) TO nexora_r1m_admit,nexora_r1m_test;
GRANT EXECUTE ON FUNCTION r1_runtime.inventory(bigint,bigint,text,bytea) TO nexora_r1m_admin;
GRANT EXECUTE ON FUNCTION r1_runtime.control(bigint,bigint,text,bytea,bytea),r1_runtime.preview(bigint,bigint,text,bytea,text,text,text,bytea) TO nexora_r1m_admit,nexora_r1m_test;
RESET ROLE;
REVOKE ALL ON FUNCTION r1_security.immutable_history() FROM PUBLIC;
GRANT USAGE ON SCHEMA r1_security,r1_definition TO nexora_r1m_admin;
GRANT EXECUTE ON FUNCTION r1_security.set_policy(bigint,bigint,text,bigint,boolean,boolean,boolean,boolean,boolean,boolean),r1_definition.set_enabled(bigint,bigint,text,text,bigint,boolean) TO nexora_r1m_admin;
-- Specific helper permissions, no role membership or direct table access.
GRANT USAGE ON SCHEMA r1_runtime TO nexora_r1m_security_owner;
GRANT EXECUTE ON FUNCTION r1_runtime.append_only() TO nexora_r1m_security_owner;
GRANT EXECUTE ON FUNCTION r1_security.context(bigint,bigint,text,text) TO nexora_r1m_definition_owner;
COMMIT;
