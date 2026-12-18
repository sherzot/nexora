-- ADR-016/C38 NEW databases only. Review before apply; not executed by source tests.
-- Roles, disabled seed records, passwords and CONNECT/HBA are a separate bootstrap.
BEGIN;
DO $$ BEGIN
 IF current_database() NOT IN ('nexora_r0_pilot','nexora_r0_pilot_test') OR session_user<>'postgres' THEN
  RAISE EXCEPTION 'fixed fresh pilot target required';
 END IF;
END $$;
CREATE SCHEMA r0_security AUTHORIZATION nexora_r0p_security_owner;
CREATE SCHEMA r0_scope AUTHORIZATION nexora_r0p_scope_owner;
CREATE SCHEMA r0_definition AUTHORIZATION nexora_r0p_definition_owner;
CREATE SCHEMA r0_assignment AUTHORIZATION nexora_r0p_assignment_owner;
CREATE SCHEMA r0_runtime AUTHORIZATION nexora_r0p_runtime_owner;
REVOKE ALL ON SCHEMA r0_security,r0_scope,r0_definition,r0_assignment,r0_runtime FROM PUBLIC;

SET LOCAL ROLE nexora_r0p_security_owner;
ALTER DEFAULT PRIVILEGES REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC;
CREATE TABLE r0_security.bindings(
 uid bigint NOT NULL CHECK(uid BETWEEN 0 AND 4294967295), gid bigint NOT NULL CHECK(gid BETWEEN 0 AND 4294967295),
 operator_id text NOT NULL CHECK(octet_length(operator_id) BETWEEN 1 AND 256),
 workload text NOT NULL CHECK(octet_length(workload) BETWEEN 1 AND 256),
 revision bigint NOT NULL CHECK(revision>0), enabled boolean NOT NULL DEFAULT false,
 PRIMARY KEY(uid,gid),UNIQUE(operator_id,workload));
CREATE TABLE r0_security.policies(
 operator_id text NOT NULL,workload text NOT NULL,basis text NOT NULL CHECK(octet_length(basis) BETWEEN 1 AND 256),
 revision bigint NOT NULL CHECK(revision>0),can_issue boolean NOT NULL DEFAULT false,
 can_create boolean NOT NULL DEFAULT false,can_read boolean NOT NULL DEFAULT false,can_admin boolean NOT NULL DEFAULT false,
 approval_required boolean NOT NULL DEFAULT true,independent_required boolean NOT NULL DEFAULT true,
 PRIMARY KEY(operator_id,workload),FOREIGN KEY(operator_id,workload) REFERENCES r0_security.bindings(operator_id,workload));
CREATE TABLE r0_security.sessions(
 operator_id text NOT NULL,workload text NOT NULL,project_id text NOT NULL,
 decision_ref text NOT NULL CHECK(octet_length(decision_ref) BETWEEN 1 AND 256),
 generation_ref text NOT NULL CHECK(octet_length(generation_ref) BETWEEN 1 AND 256),
 decision_revision bigint NOT NULL CHECK(decision_revision>0),policy_revision bigint NOT NULL CHECK(policy_revision>0),
 active boolean NOT NULL DEFAULT false,PRIMARY KEY(operator_id,workload,project_id),
 FOREIGN KEY(operator_id,workload) REFERENCES r0_security.policies(operator_id,workload));
CREATE TABLE r0_security.history(seq bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,kind text NOT NULL,record jsonb NOT NULL);
CREATE FUNCTION r0_security.audit_source() RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog AS $$
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'source deletion denied'; END IF;
 IF TG_OP='UPDATE' THEN
  IF TG_TABLE_NAME='bindings' THEN
   IF (NEW.uid<>OLD.uid OR NEW.gid<>OLD.gid OR NEW.operator_id<>OLD.operator_id OR NEW.workload<>OLD.workload OR OLD.revision=9223372036854775807 OR NEW.revision<>OLD.revision+1) THEN RAISE EXCEPTION 'binding identity/revision immutable'; END IF;
  END IF;
  IF TG_TABLE_NAME='policies' THEN
   IF (NEW.operator_id<>OLD.operator_id OR NEW.workload<>OLD.workload OR NEW.basis<>OLD.basis OR OLD.revision=9223372036854775807 OR NEW.revision<>OLD.revision+1) THEN RAISE EXCEPTION 'policy identity/revision immutable'; END IF;
  END IF;
  IF TG_TABLE_NAME='sessions' THEN
   IF (NEW.operator_id<>OLD.operator_id OR NEW.workload<>OLD.workload OR NEW.project_id<>OLD.project_id OR NEW.decision_revision<=OLD.decision_revision) THEN RAISE EXCEPTION 'new exact session decision required'; END IF;
  END IF;
 END IF;
 INSERT INTO r0_security.history(kind,record) VALUES(TG_TABLE_NAME,to_jsonb(NEW));RETURN NEW;
END $$;
CREATE TRIGGER audit_binding BEFORE INSERT OR UPDATE OR DELETE ON r0_security.bindings FOR EACH ROW EXECUTE FUNCTION r0_security.audit_source();
CREATE TRIGGER audit_policy BEFORE INSERT OR UPDATE OR DELETE ON r0_security.policies FOR EACH ROW EXECUTE FUNCTION r0_security.audit_source();
CREATE TRIGGER audit_session BEFORE INSERT OR UPDATE OR DELETE ON r0_security.sessions FOR EACH ROW EXECUTE FUNCTION r0_security.audit_source();
CREATE FUNCTION r0_security.lock_account(u bigint,g bigint) RETURNS TABLE(operator_id text,workload text,binding_revision bigint,binding_enabled boolean,basis text,policy_revision bigint,can_issue boolean,can_create boolean,can_read boolean,can_admin boolean,approval_required boolean,independent_required boolean)
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE b r0_security.bindings%ROWTYPE;p r0_security.policies%ROWTYPE;
BEGIN
 SELECT * INTO b FROM r0_security.bindings WHERE uid=u AND gid=g FOR SHARE;
 IF NOT FOUND OR NOT b.enabled THEN RAISE EXCEPTION 'scope unavailable'; END IF;
 SELECT q.* INTO p FROM r0_security.policies q WHERE q.operator_id=b.operator_id AND q.workload=b.workload FOR SHARE;
 IF NOT FOUND THEN RAISE EXCEPTION 'scope unavailable'; END IF;
 RETURN QUERY SELECT b.operator_id,b.workload,b.revision,b.enabled,p.basis,p.revision,p.can_issue,p.can_create,p.can_read,p.can_admin,p.approval_required,p.independent_required;
END $$;
CREATE FUNCTION r0_security.lock_session(op text,w text,p text) RETURNS SETOF r0_security.sessions
 LANGUAGE sql SECURITY DEFINER SET search_path=pg_catalog AS $$ SELECT * FROM r0_security.sessions WHERE operator_id=op AND workload=w AND project_id=p FOR SHARE $$;
CREATE FUNCTION r0_security.record_session(op text,w text,p text,decision text,generation text,drev bigint,prev bigint) RETURNS void
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
BEGIN
 IF p<>'project_r0_pilot_01' OR octet_length(decision) NOT BETWEEN 1 AND 256 OR octet_length(generation) NOT BETWEEN 1 AND 256 OR drev<=0 OR prev<=0 THEN RAISE EXCEPTION 'invalid session'; END IF;
 INSERT INTO r0_security.sessions VALUES(op,w,p,decision,generation,drev,prev,true)
 ON CONFLICT(operator_id,workload,project_id) DO UPDATE SET decision_ref=EXCLUDED.decision_ref,generation_ref=EXCLUDED.generation_ref,decision_revision=EXCLUDED.decision_revision,policy_revision=EXCLUDED.policy_revision,active=true;
END $$;
CREATE FUNCTION r0_security.set_policy(expected bigint,issue_allowed boolean,create_allowed boolean,read_allowed boolean,admin_allowed boolean,approval boolean,independent boolean) RETURNS bigint
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE next_revision bigint;
BEGIN
 UPDATE r0_security.policies SET revision=revision+1,can_issue=issue_allowed,can_create=create_allowed,can_read=read_allowed,can_admin=admin_allowed,approval_required=approval,independent_required=independent
 WHERE operator_id='operator_local_pilot_01' AND workload='workload_r0_cli_01' AND revision=expected AND revision<9223372036854775807 RETURNING revision INTO next_revision;
 IF NOT FOUND THEN RAISE EXCEPTION 'policy revision conflict'; END IF;RETURN next_revision;
END $$;
REVOKE ALL ON ALL FUNCTIONS IN SCHEMA r0_security FROM PUBLIC;
REVOKE ALL ON ALL TABLES IN SCHEMA r0_security FROM PUBLIC;
RESET ROLE;

SET LOCAL ROLE nexora_r0p_scope_owner;
ALTER DEFAULT PRIVILEGES REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC;
CREATE TABLE r0_scope.memberships(operator_id text NOT NULL,workload text NOT NULL,organization_id text NOT NULL,tenant_id text NOT NULL,project_id text NOT NULL,revision bigint NOT NULL CHECK(revision>0),enabled boolean NOT NULL DEFAULT false,PRIMARY KEY(operator_id,workload,project_id));
CREATE TABLE r0_scope.history(seq bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,record jsonb NOT NULL);
CREATE FUNCTION r0_scope.audit_source() RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog AS $$
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'scope deletion denied'; END IF;
 IF TG_OP='UPDATE' AND (NEW.operator_id<>OLD.operator_id OR NEW.workload<>OLD.workload OR NEW.organization_id<>OLD.organization_id OR NEW.tenant_id<>OLD.tenant_id OR NEW.project_id<>OLD.project_id OR OLD.revision=9223372036854775807 OR NEW.revision<>OLD.revision+1) THEN RAISE EXCEPTION 'scope identity/revision immutable'; END IF;
 INSERT INTO r0_scope.history(record) VALUES(to_jsonb(NEW));RETURN NEW;
END $$;
CREATE TRIGGER audit_scope BEFORE INSERT OR UPDATE OR DELETE ON r0_scope.memberships FOR EACH ROW EXECUTE FUNCTION r0_scope.audit_source();
CREATE FUNCTION r0_scope.lock_scope(op text,w text,p text) RETURNS SETOF r0_scope.memberships LANGUAGE sql SECURITY DEFINER SET search_path=pg_catalog AS $$ SELECT * FROM r0_scope.memberships WHERE operator_id=op AND workload=w AND project_id=p FOR SHARE $$;
CREATE FUNCTION r0_scope.set_enabled(expected bigint,value boolean) RETURNS bigint LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE next_revision bigint;BEGIN UPDATE r0_scope.memberships SET enabled=value,revision=revision+1 WHERE operator_id='operator_local_pilot_01' AND workload='workload_r0_cli_01' AND project_id='project_r0_pilot_01' AND revision=expected AND revision<9223372036854775807 RETURNING revision INTO next_revision;IF NOT FOUND THEN RAISE EXCEPTION 'scope revision conflict';END IF;RETURN next_revision;END $$;
REVOKE ALL ON ALL FUNCTIONS IN SCHEMA r0_scope FROM PUBLIC;
REVOKE ALL ON ALL TABLES IN SCHEMA r0_scope FROM PUBLIC;
RESET ROLE;

SET LOCAL ROLE nexora_r0p_definition_owner;
ALTER DEFAULT PRIVILEGES REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC;
CREATE TABLE r0_definition.instances(project_id text NOT NULL,definition_id text NOT NULL,instance_id text NOT NULL,configuration text NOT NULL,revision bigint NOT NULL CHECK(revision>0),enabled boolean NOT NULL DEFAULT false,PRIMARY KEY(project_id,instance_id));
CREATE TABLE r0_definition.history(seq bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,record jsonb NOT NULL);
CREATE FUNCTION r0_definition.audit_source() RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog AS $$
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'definition deletion denied'; END IF;
 IF TG_OP='UPDATE' AND (NEW.project_id<>OLD.project_id OR NEW.definition_id<>OLD.definition_id OR NEW.instance_id<>OLD.instance_id OR NEW.configuration<>OLD.configuration OR OLD.revision=9223372036854775807 OR NEW.revision<>OLD.revision+1) THEN RAISE EXCEPTION 'definition identity/revision immutable'; END IF;
 INSERT INTO r0_definition.history(record) VALUES(to_jsonb(NEW));RETURN NEW;
END $$;
CREATE TRIGGER audit_definition BEFORE INSERT OR UPDATE OR DELETE ON r0_definition.instances FOR EACH ROW EXECUTE FUNCTION r0_definition.audit_source();
CREATE FUNCTION r0_definition.lock_instance(p text,i text) RETURNS SETOF r0_definition.instances LANGUAGE sql SECURITY DEFINER SET search_path=pg_catalog AS $$ SELECT * FROM r0_definition.instances WHERE project_id=p AND instance_id=i FOR SHARE $$;
CREATE FUNCTION r0_definition.set_enabled(expected bigint,value boolean) RETURNS bigint LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE next_revision bigint;BEGIN UPDATE r0_definition.instances SET enabled=value,revision=revision+1 WHERE project_id='project_r0_pilot_01' AND instance_id='instance_created_only_01' AND revision=expected AND revision<9223372036854775807 RETURNING revision INTO next_revision;IF NOT FOUND THEN RAISE EXCEPTION 'definition revision conflict';END IF;RETURN next_revision;END $$;
REVOKE ALL ON ALL FUNCTIONS IN SCHEMA r0_definition FROM PUBLIC;
REVOKE ALL ON ALL TABLES IN SCHEMA r0_definition FROM PUBLIC;
RESET ROLE;

SET LOCAL ROLE nexora_r0p_assignment_owner;
ALTER DEFAULT PRIVILEGES REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC;
CREATE TABLE r0_assignment.assignments(project_id text NOT NULL,task_id text NOT NULL,assignment text NOT NULL,instance_id text NOT NULL,configuration text NOT NULL,revision bigint NOT NULL CHECK(revision>0),enabled boolean NOT NULL DEFAULT false,PRIMARY KEY(project_id,task_id));
CREATE TABLE r0_assignment.history(seq bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,record jsonb NOT NULL);
CREATE FUNCTION r0_assignment.audit_source() RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog AS $$
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'assignment deletion denied'; END IF;
 IF TG_OP='UPDATE' AND (NEW.project_id<>OLD.project_id OR NEW.task_id<>OLD.task_id OR NEW.assignment<>OLD.assignment OR NEW.instance_id<>OLD.instance_id OR NEW.configuration<>OLD.configuration OR OLD.revision=9223372036854775807 OR NEW.revision<>OLD.revision+1) THEN RAISE EXCEPTION 'assignment identity/revision immutable'; END IF;
 INSERT INTO r0_assignment.history(record) VALUES(to_jsonb(NEW));RETURN NEW;
END $$;
CREATE TRIGGER audit_assignment BEFORE INSERT OR UPDATE OR DELETE ON r0_assignment.assignments FOR EACH ROW EXECUTE FUNCTION r0_assignment.audit_source();
CREATE FUNCTION r0_assignment.lock_assignment(p text,t text) RETURNS SETOF r0_assignment.assignments LANGUAGE sql SECURITY DEFINER SET search_path=pg_catalog AS $$ SELECT * FROM r0_assignment.assignments WHERE project_id=p AND task_id=t FOR SHARE $$;
CREATE FUNCTION r0_assignment.set_enabled(expected bigint,value boolean) RETURNS bigint LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE next_revision bigint;BEGIN UPDATE r0_assignment.assignments SET enabled=value,revision=revision+1 WHERE project_id='project_r0_pilot_01' AND task_id='task_record_created_only_01' AND revision=expected AND revision<9223372036854775807 RETURNING revision INTO next_revision;IF NOT FOUND THEN RAISE EXCEPTION 'assignment revision conflict';END IF;RETURN next_revision;END $$;
REVOKE ALL ON ALL FUNCTIONS IN SCHEMA r0_assignment FROM PUBLIC;
REVOKE ALL ON ALL TABLES IN SCHEMA r0_assignment FROM PUBLIC;
RESET ROLE;

SET LOCAL ROLE nexora_r0p_security_owner;
ALTER TABLE r0_security.history ADD CONSTRAINT bounded_history CHECK(seq BETWEEN 1 AND 256 AND octet_length(record::text)<=1024);
CREATE FUNCTION r0_security.deny_history_change() RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog AS $$ BEGIN RAISE EXCEPTION 'immutable source history'; END $$;
CREATE TRIGGER immutable_history BEFORE UPDATE OR DELETE ON r0_security.history FOR EACH ROW EXECUTE FUNCTION r0_security.deny_history_change();
RESET ROLE;

SET LOCAL ROLE nexora_r0p_scope_owner;
ALTER TABLE r0_scope.history ADD CONSTRAINT bounded_history CHECK(seq BETWEEN 1 AND 256 AND octet_length(record::text)<=1024);
CREATE FUNCTION r0_scope.deny_history_change() RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog AS $$ BEGIN RAISE EXCEPTION 'immutable source history'; END $$;
CREATE TRIGGER immutable_history BEFORE UPDATE OR DELETE ON r0_scope.history FOR EACH ROW EXECUTE FUNCTION r0_scope.deny_history_change();
RESET ROLE;

SET LOCAL ROLE nexora_r0p_definition_owner;
ALTER TABLE r0_definition.history ADD CONSTRAINT bounded_history CHECK(seq BETWEEN 1 AND 256 AND octet_length(record::text)<=1024);
CREATE FUNCTION r0_definition.deny_history_change() RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog AS $$ BEGIN RAISE EXCEPTION 'immutable source history'; END $$;
CREATE TRIGGER immutable_history BEFORE UPDATE OR DELETE ON r0_definition.history FOR EACH ROW EXECUTE FUNCTION r0_definition.deny_history_change();
RESET ROLE;

SET LOCAL ROLE nexora_r0p_assignment_owner;
ALTER TABLE r0_assignment.history ADD CONSTRAINT bounded_history CHECK(seq BETWEEN 1 AND 256 AND octet_length(record::text)<=1024);
CREATE FUNCTION r0_assignment.deny_history_change() RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog AS $$ BEGIN RAISE EXCEPTION 'immutable source history'; END $$;
CREATE TRIGGER immutable_history BEFORE UPDATE OR DELETE ON r0_assignment.history FOR EACH ROW EXECUTE FUNCTION r0_assignment.deny_history_change();
RESET ROLE;
-- Exact source-call grants; no owner membership or raw-table grants.
GRANT USAGE ON SCHEMA r0_security,r0_scope,r0_definition,r0_assignment TO nexora_r0p_runtime_owner;
GRANT EXECUTE ON FUNCTION r0_security.lock_account(bigint,bigint),r0_security.lock_session(text,text,text),r0_security.record_session(text,text,text,text,text,bigint,bigint) TO nexora_r0p_runtime_owner;
GRANT EXECUTE ON FUNCTION r0_scope.lock_scope(text,text,text) TO nexora_r0p_runtime_owner;
GRANT EXECUTE ON FUNCTION r0_definition.lock_instance(text,text) TO nexora_r0p_runtime_owner;
GRANT EXECUTE ON FUNCTION r0_assignment.lock_assignment(text,text) TO nexora_r0p_runtime_owner;
SET LOCAL ROLE nexora_r0p_runtime_owner;
ALTER DEFAULT PRIVILEGES REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC;
CREATE TABLE r0_runtime.capacity(singleton boolean PRIMARY KEY CHECK(singleton),slots integer NOT NULL CHECK(slots BETWEEN 0 AND 1000),reserved_bytes bigint NOT NULL CHECK(reserved_bytes=slots::bigint*65536),CHECK(reserved_bytes+1572864<=67108864));
INSERT INTO r0_runtime.capacity VALUES(true,0,0);
CREATE TABLE r0_runtime.requests(
 namespace bytea NOT NULL CHECK(octet_length(namespace) BETWEEN 1 AND 1024),token bytea NOT NULL CHECK(octet_length(token)=32),
 project_id text NOT NULL CHECK(octet_length(project_id) BETWEEN 1 AND 256),intent bytea NOT NULL CHECK(octet_length(intent) BETWEEN 1 AND 8192),
 disposition text NOT NULL CHECK(disposition IN ('Issued','Accepted','Rejected')),
 issue_prepare bytea NOT NULL CHECK(octet_length(issue_prepare)=32),issue_generation text NOT NULL CHECK(octet_length(issue_generation) BETWEEN 1 AND 256),
 run_id bytea CHECK(octet_length(run_id)=16),event_id bytea CHECK(octet_length(event_id)=32),prepare bytea CHECK(octet_length(prepare)=32),PRIMARY KEY(namespace,token),
 CHECK((disposition='Issued' AND run_id IS NULL AND event_id IS NULL AND prepare IS NULL) OR (disposition='Accepted' AND run_id IS NOT NULL AND event_id IS NOT NULL AND prepare IS NOT NULL) OR(disposition='Rejected' AND run_id IS NULL AND event_id IS NOT NULL AND prepare IS NOT NULL)));
CREATE TABLE r0_runtime.runs(
 run_id bytea PRIMARY KEY CHECK(octet_length(run_id)=16),namespace bytea NOT NULL,token bytea NOT NULL,
 state text NOT NULL CHECK(state='Created'),revision bigint NOT NULL CHECK(revision=1),projection bytea NOT NULL CHECK(octet_length(projection) BETWEEN 1 AND 8192),event_id bytea NOT NULL CHECK(octet_length(event_id)=32),
 UNIQUE(namespace,token),UNIQUE(namespace,token,run_id),FOREIGN KEY(namespace,token) REFERENCES r0_runtime.requests(namespace,token) DEFERRABLE INITIALLY DEFERRED);
CREATE TABLE r0_runtime.evidence(
 event_id bytea PRIMARY KEY CHECK(octet_length(event_id)=32),namespace bytea NOT NULL,token bytea NOT NULL,run_id bytea CHECK(octet_length(run_id)=16),prepare bytea NOT NULL CHECK(octet_length(prepare)=32),body bytea NOT NULL CHECK(octet_length(body) BETWEEN 1 AND 8192),UNIQUE(namespace,token),UNIQUE(namespace,token,event_id),
 FOREIGN KEY(namespace,token) REFERENCES r0_runtime.requests(namespace,token) DEFERRABLE INITIALLY DEFERRED,
 FOREIGN KEY(namespace,token,run_id) REFERENCES r0_runtime.runs(namespace,token,run_id) DEFERRABLE INITIALLY DEFERRED);
ALTER TABLE r0_runtime.requests ADD CONSTRAINT accepted_run FOREIGN KEY(namespace,token,run_id) REFERENCES r0_runtime.runs(namespace,token,run_id) DEFERRABLE INITIALLY DEFERRED;
ALTER TABLE r0_runtime.requests ADD CONSTRAINT final_evidence FOREIGN KEY(namespace,token,event_id) REFERENCES r0_runtime.evidence(namespace,token,event_id) DEFERRABLE INITIALLY DEFERRED;
ALTER TABLE r0_runtime.runs ADD CONSTRAINT run_evidence FOREIGN KEY(namespace,token,event_id) REFERENCES r0_runtime.evidence(namespace,token,event_id) DEFERRABLE INITIALLY DEFERRED;
CREATE FUNCTION r0_runtime.guard_request() RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog AS $$
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'request deletion denied';END IF;
 IF OLD.disposition<>'Issued' OR NEW.namespace IS DISTINCT FROM OLD.namespace OR NEW.token IS DISTINCT FROM OLD.token OR NEW.project_id IS DISTINCT FROM OLD.project_id OR NEW.intent IS DISTINCT FROM OLD.intent OR NEW.issue_prepare IS DISTINCT FROM OLD.issue_prepare OR NEW.issue_generation IS DISTINCT FROM OLD.issue_generation THEN RAISE EXCEPTION 'immutable request binding/history';END IF;RETURN NEW;
END $$;
CREATE TRIGGER immutable_request BEFORE UPDATE OR DELETE ON r0_runtime.requests FOR EACH ROW EXECUTE FUNCTION r0_runtime.guard_request();
CREATE FUNCTION r0_runtime.deny_history_change() RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog AS $$ BEGIN RAISE EXCEPTION 'immutable Runtime history';END $$;
CREATE TRIGGER immutable_run BEFORE UPDATE OR DELETE ON r0_runtime.runs FOR EACH ROW EXECUTE FUNCTION r0_runtime.deny_history_change();
CREATE TRIGGER immutable_evidence BEFORE UPDATE OR DELETE ON r0_runtime.evidence FOR EACH ROW EXECUTE FUNCTION r0_runtime.deny_history_change();
CREATE FUNCTION r0_runtime.lp(v text) RETURNS bytea LANGUAGE sql IMMUTABLE STRICT SET search_path=pg_catalog AS $$ SELECT int2send(octet_length(v)::smallint)||convert_to(v,'UTF8') $$;
CREATE FUNCTION r0_runtime.context(u bigint,g bigint,p text,i text,t text,full_sources boolean) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE a record;s record;d record;assignment record;session record;result jsonb;
BEGIN
 SELECT * INTO a FROM r0_security.lock_account(u,g);IF NOT FOUND THEN RAISE EXCEPTION 'scope unavailable';END IF;
 SELECT * INTO s FROM r0_scope.lock_scope(a.operator_id,a.workload,p);IF NOT FOUND OR NOT s.enabled THEN RAISE EXCEPTION 'scope unavailable';END IF;
 result:=jsonb_build_object('account',to_jsonb(a),'scope',to_jsonb(s));
 IF full_sources THEN
  SELECT * INTO d FROM r0_definition.lock_instance(p,i);IF NOT FOUND THEN RAISE EXCEPTION 'source unavailable';END IF;
  SELECT * INTO assignment FROM r0_assignment.lock_assignment(p,t);IF NOT FOUND THEN RAISE EXCEPTION 'source unavailable';END IF;
  SELECT * INTO session FROM r0_security.lock_session(a.operator_id,a.workload,p);
  IF NOT FOUND OR NOT session.active OR session.policy_revision<>a.policy_revision THEN RAISE EXCEPTION 'session unavailable';END IF;
  result:=result||jsonb_build_object('definition',to_jsonb(d),'assignment',to_jsonb(assignment),'session',to_jsonb(session));
 END IF;RETURN result;
END $$;
CREATE FUNCTION r0_runtime.namespace(c jsonb) RETURNS bytea LANGUAGE sql IMMUTABLE STRICT SET search_path=pg_catalog AS $$ SELECT convert_to('NXNS0001','UTF8')||r0_runtime.lp('record-created-only')||r0_runtime.lp(c->'scope'->>'tenant_id')||r0_runtime.lp(c->'account'->>'workload') $$;
CREATE FUNCTION r0_runtime.material(c jsonb) RETURNS bytea LANGUAGE sql IMMUTABLE STRICT SET search_path=pg_catalog AS $$ SELECT convert_to('NXRP0001','UTF8')||r0_runtime.lp('record-created-only')||r0_runtime.lp(c->'scope'->>'project_id')||r0_runtime.lp(c->'definition'->>'instance_id')||r0_runtime.lp(c->'definition'->>'configuration')||r0_runtime.lp(c->'assignment'->>'task_id')||r0_runtime.lp(c->'assignment'->>'assignment') $$;
CREATE FUNCTION r0_runtime.projection(c jsonb) RETURNS bytea LANGUAGE sql IMMUTABLE STRICT SET search_path=pg_catalog AS $$
 SELECT convert_to('NXLP0001','UTF8')||r0_runtime.lp(c->'account'->>'operator_id')||r0_runtime.lp(c->'account'->>'workload')||r0_runtime.lp(c->'scope'->>'organization_id')||r0_runtime.lp(c->'scope'->>'tenant_id')||r0_runtime.lp(c->'scope'->>'project_id')||r0_runtime.lp(c->'definition'->>'definition_id')||r0_runtime.lp(c->'definition'->>'instance_id')||r0_runtime.lp(c->'definition'->>'configuration')||r0_runtime.lp(c->'assignment'->>'task_id')||r0_runtime.lp(c->'assignment'->>'assignment')||r0_runtime.lp(c->'account'->>'basis')||r0_runtime.lp(c->'session'->>'decision_ref')||r0_runtime.lp(c->'session'->>'generation_ref')||r0_runtime.lp('owner-local-created-only-v1')||int8send((c->'account'->>'binding_revision')::bigint)||int8send((c->'account'->>'policy_revision')::bigint)||int8send((c->'scope'->>'revision')::bigint)||int8send((c->'definition'->>'revision')::bigint)||int8send((c->'assignment'->>'revision')::bigint) $$;
CREATE FUNCTION r0_runtime.check_create(c jsonb) RETURNS void LANGUAGE plpgsql SET search_path=pg_catalog AS $$
BEGIN
 IF NOT(c->'account'->>'can_read')::boolean OR NOT(c->'account'->>'can_create')::boolean OR(c->'account'->>'approval_required')::boolean OR(c->'account'->>'independent_required')::boolean THEN RAISE EXCEPTION 'create unavailable';END IF;
 IF c->'assignment'->>'instance_id'<>c->'definition'->>'instance_id' OR c->'assignment'->>'configuration'<>c->'definition'->>'configuration' THEN RAISE EXCEPTION 'source binding unavailable';END IF;
END $$;
CREATE FUNCTION r0_runtime.issue(u bigint,g bigint,p text,i text,t text,token_value bytea,material bytea,prep bytea) RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;ns bytea;cap r0_runtime.capacity%ROWTYPE;prior r0_runtime.requests%ROWTYPE;
BEGIN
 c:=r0_runtime.context(u,g,p,i,t,true);PERFORM r0_runtime.check_create(c);
 IF NOT(c->'account'->>'can_issue')::boolean OR NOT(c->'definition'->>'enabled')::boolean OR NOT(c->'assignment'->>'enabled')::boolean THEN RAISE EXCEPTION 'issue unavailable';END IF;
 IF octet_length(token_value)<>32 OR octet_length(prep)<>32 OR material IS DISTINCT FROM r0_runtime.material(c) THEN RAISE EXCEPTION 'invalid request binding';END IF;
 ns:=r0_runtime.namespace(c);SELECT * INTO cap FROM r0_runtime.capacity WHERE singleton FOR UPDATE;
 SELECT * INTO prior FROM r0_runtime.requests WHERE namespace=ns AND token=token_value FOR UPDATE;
 IF FOUND THEN IF prior.intent IS DISTINCT FROM material OR prior.project_id<>p OR prior.issue_prepare<>prep THEN RAISE EXCEPTION 'request conflict';END IF;RETURN;END IF;
 IF cap.slots>=1000 THEN RAISE EXCEPTION 'capacity';END IF;
 INSERT INTO r0_runtime.requests(namespace,token,project_id,intent,disposition,issue_prepare,issue_generation) VALUES(ns,token_value,p,material,'Issued',prep,c->'session'->>'generation_ref');
 UPDATE r0_runtime.capacity SET slots=slots+1,reserved_bytes=reserved_bytes+65536 WHERE singleton;
END $$;
CREATE FUNCTION r0_runtime.lookup(u bigint,g bigint,p text,token_value bytea,material bytea) RETURNS TABLE(disposition text,run_id bytea,event_id bytea,projection bytea,evidence bytea,prepare bytea,issue_prepare bytea,issue_generation text) LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;ns bytea;r r0_runtime.requests%ROWTYPE;
BEGIN
 c:=r0_runtime.context(u,g,p,'','',false);IF NOT(c->'account'->>'can_read')::boolean THEN RAISE EXCEPTION 'read unavailable';END IF;
 ns:=r0_runtime.namespace(c);PERFORM 1 FROM r0_runtime.capacity WHERE singleton FOR UPDATE;
 SELECT * INTO r FROM r0_runtime.requests WHERE namespace=ns AND token=token_value AND project_id=p FOR UPDATE;
 IF NOT FOUND THEN RAISE EXCEPTION 'request unavailable';END IF;IF r.intent IS DISTINCT FROM material THEN RAISE EXCEPTION 'request conflict';END IF;
 RETURN QUERY SELECT r.disposition,r.run_id,r.event_id,ru.projection,e.body,r.prepare,r.issue_prepare,r.issue_generation FROM (SELECT 1) x LEFT JOIN r0_runtime.runs ru ON ru.run_id=r.run_id LEFT JOIN r0_runtime.evidence e ON e.event_id=r.event_id;
END $$;
CREATE FUNCTION r0_runtime.finish(u bigint,g bigint,p text,i text,t text,token_value bytea,material bytea,proposed_run bytea,event_value bytea,launch bytea,prep bytea) RETURNS TABLE(disposition text,evidence bytea) LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;ns bytea;r r0_runtime.requests%ROWTYPE;created boolean;run_value bytea;body bytea;
BEGIN
 c:=r0_runtime.context(u,g,p,i,t,true);ns:=r0_runtime.namespace(c);PERFORM 1 FROM r0_runtime.capacity WHERE singleton FOR UPDATE;
 SELECT * INTO r FROM r0_runtime.requests WHERE namespace=ns AND token=token_value AND project_id=p FOR UPDATE;
 IF NOT FOUND OR r.intent IS DISTINCT FROM material THEN RAISE EXCEPTION 'request unavailable or conflict';END IF;
 IF r.disposition<>'Issued' THEN RAISE EXCEPTION 'already finalized; use authorized lookup';END IF;
 PERFORM r0_runtime.check_create(c);
 IF material IS DISTINCT FROM r0_runtime.material(c) OR launch IS DISTINCT FROM r0_runtime.projection(c) OR octet_length(proposed_run)<>16 OR octet_length(event_value)<>32 OR octet_length(prep)<>32 THEN RAISE EXCEPTION 'invalid acceptance binding';END IF;
 created:=(c->'definition'->>'enabled')::boolean AND(c->'assignment'->>'enabled')::boolean;run_value:=CASE WHEN created THEN proposed_run ELSE NULL END;
 body:=convert_to(jsonb_build_object('version',1,'namespace',encode(ns,'hex'),'token',encode(token_value,'hex'),'disposition',CASE WHEN created THEN 'Accepted' ELSE 'Rejected' END,'run',CASE WHEN created THEN encode(run_value,'hex') ELSE '' END,'event',encode(event_value,'hex'),'intent',encode(sha256(material),'hex'),'projection',encode(sha256(launch),'hex'),'prepare',encode(prep,'hex'),'decision',c->'session'->>'decision_ref','generation',c->'session'->>'generation_ref','reason',CASE WHEN created THEN 'created' ELSE 'source-disabled' END,'custody','owner-local-created-only-v1')::text,'UTF8');
 IF created THEN INSERT INTO r0_runtime.runs VALUES(run_value,ns,token_value,'Created',1,launch,event_value);END IF;
 INSERT INTO r0_runtime.evidence VALUES(event_value,ns,token_value,run_value,prep,body);
 UPDATE r0_runtime.requests SET disposition=CASE WHEN created THEN 'Accepted' ELSE 'Rejected' END,run_id=run_value,event_id=event_value,prepare=prep WHERE namespace=ns AND token=token_value;
 RETURN QUERY SELECT CASE WHEN created THEN 'Accepted' ELSE 'Rejected' END,body;
END $$;
CREATE FUNCTION r0_runtime.open_gate(u bigint,g bigint,p text,policy_revision bigint,decision text,generation text,decision_revision bigint) RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;
BEGIN
 c:=r0_runtime.context(u,g,p,'','',false);
 IF NOT(c->'account'->>'can_admin')::boolean OR(c->'account'->>'approval_required')::boolean OR(c->'account'->>'independent_required')::boolean OR(c->'account'->>'policy_revision')::bigint<>policy_revision THEN RAISE EXCEPTION 'admin unavailable';END IF;
 PERFORM r0_security.record_session(c->'account'->>'operator_id',c->'account'->>'workload',p,decision,generation,decision_revision,policy_revision);
END $$;
REVOKE ALL ON ALL FUNCTIONS IN SCHEMA r0_runtime FROM PUBLIC;
REVOKE ALL ON ALL TABLES IN SCHEMA r0_runtime FROM PUBLIC;
RESET ROLE;
GRANT USAGE ON SCHEMA r0_runtime TO nexora_r0p_admit,nexora_r0p_admin,nexora_r0p_test;
GRANT EXECUTE ON FUNCTION r0_runtime.context(bigint,bigint,text,text,text,boolean),r0_runtime.issue(bigint,bigint,text,text,text,bytea,bytea,bytea),r0_runtime.lookup(bigint,bigint,text,bytea,bytea),r0_runtime.finish(bigint,bigint,text,text,text,bytea,bytea,bytea,bytea,bytea,bytea) TO nexora_r0p_admit,nexora_r0p_test;
GRANT EXECUTE ON FUNCTION r0_runtime.context(bigint,bigint,text,text,text,boolean),r0_runtime.open_gate(bigint,bigint,text,bigint,text,text,bigint) TO nexora_r0p_admin;
GRANT USAGE ON SCHEMA r0_security,r0_scope,r0_definition,r0_assignment TO nexora_r0p_admin;
GRANT EXECUTE ON FUNCTION r0_security.set_policy(bigint,boolean,boolean,boolean,boolean,boolean,boolean),r0_scope.set_enabled(bigint,boolean),r0_definition.set_enabled(bigint,boolean),r0_assignment.set_enabled(bigint,boolean) TO nexora_r0p_admin;
-- C38 admin continuity amendment BEGIN
SET LOCAL ROLE nexora_r0p_security_owner;
CREATE TABLE r0_security.decision_generations(operator_id text NOT NULL,workload text NOT NULL,project_id text NOT NULL,generation text NOT NULL CHECK(octet_length(generation) BETWEEN 1 AND 256),PRIMARY KEY(operator_id,workload,project_id,generation));
CREATE TRIGGER immutable_generation BEFORE UPDATE OR DELETE ON r0_security.decision_generations FOR EACH ROW EXECUTE FUNCTION r0_security.deny_history_change();
CREATE OR REPLACE FUNCTION r0_security.record_session(op text,w text,p text,decision text,generation text,drev bigint,prev bigint) RETURNS void
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
BEGIN
 IF p<>'project_r0_pilot_01' OR octet_length(decision) NOT BETWEEN 1 AND 256 OR octet_length(generation)<>64 OR drev<=0 OR prev<=0 THEN RAISE EXCEPTION 'invalid session';END IF;
 INSERT INTO r0_security.decision_generations VALUES(op,w,p,generation);
 INSERT INTO r0_security.sessions VALUES(op,w,p,decision,generation,drev,prev,true)
 ON CONFLICT(operator_id,workload,project_id) DO UPDATE SET decision_ref=EXCLUDED.decision_ref,generation_ref=EXCLUDED.generation_ref,decision_revision=EXCLUDED.decision_revision,policy_revision=EXCLUDED.policy_revision,active=true;
END $$;
RESET ROLE;
SET LOCAL ROLE nexora_r0p_runtime_owner;
CREATE FUNCTION r0_runtime.admin_context(u bigint,g bigint,p text) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;s record;drev bigint:=0;
BEGIN
 c:=r0_runtime.context(u,g,p,'','',false);
 IF NOT(c->'account'->>'can_admin')::boolean THEN RAISE EXCEPTION 'admin unavailable';END IF;
 SELECT * INTO s FROM r0_security.lock_session(c->'account'->>'operator_id',c->'account'->>'workload',p);
 IF FOUND THEN drev:=s.decision_revision;END IF;
 RETURN c||jsonb_build_object('decision_revision',drev);
END $$;
REVOKE ALL ON FUNCTION r0_runtime.admin_context(bigint,bigint,text) FROM PUBLIC;
RESET ROLE;
GRANT EXECUTE ON FUNCTION r0_runtime.admin_context(bigint,bigint,text) TO nexora_r0p_admin;
-- C38 admin continuity amendment END
-- C38 store binding amendment BEGIN
SET LOCAL ROLE nexora_r0p_runtime_owner;
CREATE TABLE r0_runtime.custody_binding(singleton boolean PRIMARY KEY CHECK(singleton),store_id text NOT NULL CHECK(store_id ~ '^[0-9a-f]{64}$' AND store_id<>repeat('0',64)));
CREATE TRIGGER immutable_custody BEFORE UPDATE OR DELETE ON r0_runtime.custody_binding FOR EACH ROW EXECUTE FUNCTION r0_runtime.deny_history_change();
CREATE FUNCTION r0_runtime.bind_store(u bigint,g bigint,p text,id text) RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;existing text;
BEGIN
 c:=r0_runtime.context(u,g,p,'','',false);
 IF NOT(c->'account'->>'can_admin')::boolean OR(c->'account'->>'approval_required')::boolean OR(c->'account'->>'independent_required')::boolean THEN RAISE EXCEPTION 'admin unavailable';END IF;
 SELECT store_id INTO existing FROM r0_runtime.custody_binding WHERE singleton FOR SHARE;
 IF FOUND THEN IF existing<>id THEN RAISE EXCEPTION 'custody store mismatch';END IF;RETURN;END IF;
 IF EXISTS(SELECT 1 FROM r0_runtime.requests) THEN RAISE EXCEPTION 'existing history requires retained custody';END IF;
 INSERT INTO r0_runtime.custody_binding VALUES(true,id);
END $$;
CREATE FUNCTION r0_runtime.check_store(id text) RETURNS boolean LANGUAGE sql SECURITY DEFINER SET search_path=pg_catalog AS $$SELECT EXISTS(SELECT 1 FROM r0_runtime.custody_binding WHERE singleton AND store_id=id)$$;
CREATE FUNCTION r0_runtime.retained_count(u bigint,g bigint,p text) RETURNS bigint LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE c jsonb;n bytea;total bigint;
BEGIN
 c:=r0_runtime.context(u,g,p,'','',false);IF NOT(c->'account'->>'can_read')::boolean THEN RAISE EXCEPTION 'read unavailable';END IF;
 n:=r0_runtime.namespace(c);SELECT count(*) INTO total FROM r0_runtime.requests WHERE namespace=n AND project_id=p;RETURN total;
END $$;
REVOKE ALL ON FUNCTION r0_runtime.bind_store(bigint,bigint,text,text),r0_runtime.check_store(text),r0_runtime.retained_count(bigint,bigint,text) FROM PUBLIC;
RESET ROLE;
GRANT EXECUTE ON FUNCTION r0_runtime.bind_store(bigint,bigint,text,text) TO nexora_r0p_admin;
GRANT EXECUTE ON FUNCTION r0_runtime.check_store(text),r0_runtime.retained_count(bigint,bigint,text) TO nexora_r0p_admit,nexora_r0p_test;
-- C38 store binding amendment END
REVOKE EXECUTE ON ALL FUNCTIONS IN SCHEMA r0_security,r0_scope,r0_definition,r0_assignment,r0_runtime FROM PUBLIC;
COMMIT;
