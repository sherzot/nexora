-- C35 candidate: fresh SOURCE TEST DB ONLY; not applied.
-- Preserve c34_* fixture schema names for protocol compatibility INSIDE the C35 DB.
-- C34 v1.1 SYNTHETIC CONFORMANCE ONLY; not operational Run admission.
-- Fresh approved conformance database only. No real tenant or C33 migration.
-- Deliberately no LOGIN, public entrypoint, coordinator membership or EXECUTE grant.
BEGIN;
CREATE ROLE nexora_c35_tenant_owner NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
CREATE ROLE nexora_c35_runtime_owner NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
CREATE ROLE nexora_c35_admission NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
CREATE SCHEMA c34_tenant AUTHORIZATION nexora_c35_tenant_owner;
CREATE SCHEMA c34_runtime AUTHORIZATION nexora_c35_runtime_owner;
REVOKE ALL ON SCHEMA c34_tenant,c34_runtime FROM PUBLIC;
SET LOCAL ROLE nexora_c35_tenant_owner;
ALTER DEFAULT PRIVILEGES IN SCHEMA c34_tenant REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC;
CREATE TABLE c34_tenant.project_tenants (
 organization_id text NOT NULL CHECK(octet_length(organization_id) BETWEEN 1 AND 256),
 project_id text NOT NULL CHECK(octet_length(project_id) BETWEEN 1 AND 256),
 tenant_id text NOT NULL CHECK(octet_length(tenant_id) BETWEEN 1 AND 256),
 revision bigint NOT NULL CHECK(revision > 0), enabled boolean NOT NULL,
 PRIMARY KEY(organization_id,project_id)
);
CREATE FUNCTION c34_tenant.guard_binding() RETURNS trigger
 LANGUAGE plpgsql SET search_path=pg_catalog AS $$
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'tenant history deletion denied'; END IF;
 IF NEW.organization_id IS DISTINCT FROM OLD.organization_id
 OR NEW.project_id IS DISTINCT FROM OLD.project_id
 OR NEW.tenant_id IS DISTINCT FROM OLD.tenant_id THEN
 RAISE EXCEPTION 'tenant reassignment denied'; END IF;
 IF OLD.revision=9223372036854775807 OR NEW.revision<>OLD.revision+1 THEN
 RAISE EXCEPTION 'expected next tenant revision'; END IF;
 RETURN NEW;
END $$;
REVOKE ALL ON FUNCTION c34_tenant.guard_binding() FROM PUBLIC;
CREATE TRIGGER immutable_binding BEFORE UPDATE OR DELETE ON c34_tenant.project_tenants
 FOR EACH ROW EXECUTE FUNCTION c34_tenant.guard_binding();
REVOKE ALL ON c34_tenant.project_tenants FROM PUBLIC;
RESET ROLE;
SET LOCAL ROLE nexora_c35_runtime_owner;
ALTER DEFAULT PRIVILEGES IN SCHEMA c34_runtime REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC;
CREATE TABLE c34_runtime.capacity (
 singleton boolean PRIMARY KEY CHECK(singleton),
 retained_slots integer NOT NULL CHECK(retained_slots BETWEEN 0 AND 1000),
 reserved_bytes bigint NOT NULL CHECK(reserved_bytes=retained_slots::bigint*65536),
 global_metadata_bytes bigint NOT NULL CHECK(global_metadata_bytes BETWEEN 0 AND 1572864),
 CHECK(reserved_bytes+global_metadata_bytes<=67108864)
);
INSERT INTO c34_runtime.capacity VALUES(true,0,0,0);
CREATE TABLE c34_runtime.requests (
 namespace bytea NOT NULL CHECK(octet_length(namespace) BETWEEN 1 AND 1024),
 token bytea NOT NULL CHECK(octet_length(token)=32),
 project_id text NOT NULL CHECK(octet_length(project_id) BETWEEN 1 AND 256),
 disposition text NOT NULL CHECK(disposition IN ('Issued','Accepted','Rejected')),
 canonical_intent bytea CHECK(octet_length(canonical_intent) BETWEEN 1 AND 8192),
 intent_sha256 bytea,
 run_id bytea CHECK(octet_length(run_id)=32),
 evidence_id bytea CHECK(octet_length(evidence_id)=32),
 witness_prepare_sha256 bytea CHECK(octet_length(witness_prepare_sha256)=32),
 session_generation bytea NOT NULL CHECK(octet_length(session_generation)=32),
 metadata bytea NOT NULL CHECK(octet_length(metadata)<=4096),
 PRIMARY KEY(namespace,token),
 CHECK((canonical_intent IS NULL AND intent_sha256 IS NULL)
 OR (canonical_intent IS NOT NULL AND intent_sha256 IS NOT NULL AND octet_length(intent_sha256)=32)),
 CHECK((disposition='Issued' AND run_id IS NULL AND evidence_id IS NULL)
 OR (disposition='Accepted' AND run_id IS NOT NULL AND evidence_id IS NOT NULL AND canonical_intent IS NOT NULL AND witness_prepare_sha256 IS NOT NULL)
 OR (disposition='Rejected' AND run_id IS NULL AND evidence_id IS NOT NULL AND canonical_intent IS NOT NULL AND witness_prepare_sha256 IS NOT NULL))
);
CREATE TABLE c34_runtime.runs (
 run_id bytea PRIMARY KEY CHECK(octet_length(run_id)=32),
 namespace bytea NOT NULL, token bytea NOT NULL,
 lifecycle_state text NOT NULL CHECK(lifecycle_state='Created'),
 revision bigint NOT NULL CHECK(revision=1),
 frozen_projection bytea NOT NULL CHECK(octet_length(frozen_projection) BETWEEN 1 AND 8192),
 evidence_id bytea NOT NULL CHECK(octet_length(evidence_id)=32),
 UNIQUE(namespace,token), UNIQUE(namespace,token,run_id),
 FOREIGN KEY(namespace,token) REFERENCES c34_runtime.requests(namespace,token) DEFERRABLE INITIALLY DEFERRED
);
CREATE TABLE c34_runtime.evidence (
 evidence_id bytea PRIMARY KEY CHECK(octet_length(evidence_id)=32),
 namespace bytea NOT NULL, token bytea NOT NULL,
 run_id bytea,
 evidence_and_local_receipt bytea NOT NULL CHECK(octet_length(evidence_and_local_receipt) BETWEEN 1 AND 8192),
 witness_prepare_sha256 bytea NOT NULL CHECK(octet_length(witness_prepare_sha256)=32),
 UNIQUE(namespace,token), UNIQUE(namespace,token,evidence_id),
 FOREIGN KEY(namespace,token) REFERENCES c34_runtime.requests(namespace,token) DEFERRABLE INITIALLY DEFERRED,
 FOREIGN KEY(namespace,token,run_id) REFERENCES c34_runtime.runs(namespace,token,run_id) DEFERRABLE INITIALLY DEFERRED
);
ALTER TABLE c34_runtime.requests ADD CONSTRAINT accepted_run_binding
 FOREIGN KEY(namespace,token,run_id) REFERENCES c34_runtime.runs(namespace,token,run_id) DEFERRABLE INITIALLY DEFERRED;
ALTER TABLE c34_runtime.requests ADD CONSTRAINT final_evidence_binding
 FOREIGN KEY(namespace,token,evidence_id) REFERENCES c34_runtime.evidence(namespace,token,evidence_id) DEFERRABLE INITIALLY DEFERRED;
ALTER TABLE c34_runtime.runs ADD CONSTRAINT run_evidence_binding
 FOREIGN KEY(namespace,token,evidence_id) REFERENCES c34_runtime.evidence(namespace,token,evidence_id) DEFERRABLE INITIALLY DEFERRED;
CREATE FUNCTION c34_runtime.guard_request() RETURNS trigger
 LANGUAGE plpgsql SET search_path=pg_catalog AS $$
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'request deletion denied'; END IF;
 IF OLD.disposition<>'Issued' THEN RAISE EXCEPTION 'final disposition immutable'; END IF;
 IF NEW.namespace IS DISTINCT FROM OLD.namespace OR NEW.token IS DISTINCT FROM OLD.token
 OR NEW.project_id IS DISTINCT FROM OLD.project_id OR NEW.session_generation IS DISTINCT FROM OLD.session_generation THEN
 RAISE EXCEPTION 'request identity immutable'; END IF;
 IF OLD.canonical_intent IS NOT NULL AND NEW.canonical_intent IS DISTINCT FROM OLD.canonical_intent THEN
 RAISE EXCEPTION 'material intent immutable'; END IF;
 RETURN NEW;
END $$;
REVOKE ALL ON FUNCTION c34_runtime.guard_request() FROM PUBLIC;
CREATE TRIGGER immutable_request BEFORE UPDATE OR DELETE ON c34_runtime.requests
 FOR EACH ROW EXECUTE FUNCTION c34_runtime.guard_request();
CREATE FUNCTION c34_runtime.reject_history_change() RETURNS trigger
 LANGUAGE plpgsql SET search_path=pg_catalog AS $$
BEGIN RAISE EXCEPTION 'accepted history mutation denied'; END $$;
REVOKE ALL ON FUNCTION c34_runtime.reject_history_change() FROM PUBLIC;
CREATE TRIGGER immutable_run BEFORE UPDATE OR DELETE ON c34_runtime.runs
 FOR EACH ROW EXECUTE FUNCTION c34_runtime.reject_history_change();
CREATE TRIGGER immutable_evidence BEFORE UPDATE OR DELETE ON c34_runtime.evidence
 FOR EACH ROW EXECUTE FUNCTION c34_runtime.reject_history_change();
REVOKE ALL ON ALL TABLES IN SCHEMA c34_runtime FROM PUBLIC;
RESET ROLE;
-- No real tenant/account fixtures. The routines below serve only synthetic
-- conformance; client LOGIN credentials and fixture loading are a separate
-- explicitly owner-approved private provisioning step. No operational endpoint.

-- Synthetic sources ONLY: no C33 references, no real-account provisioning.
SET LOCAL ROLE nexora_c35_tenant_owner;
CREATE TABLE c34_tenant.actors(actor text PRIMARY KEY, organization_id text NOT NULL, project_id text NOT NULL, workload text NOT NULL, enabled boolean NOT NULL, revision bigint NOT NULL CHECK(revision>0));
CREATE TABLE c34_tenant.policy(actor text PRIMARY KEY REFERENCES c34_tenant.actors(actor), can_read boolean NOT NULL, can_create boolean NOT NULL, can_reject boolean NOT NULL, revision bigint NOT NULL CHECK(revision>0), requires_approval boolean NOT NULL DEFAULT false, requires_independent boolean NOT NULL DEFAULT false);
CREATE TABLE c34_tenant.sources(project_id text PRIMARY KEY, instance_id text NOT NULL, configuration text NOT NULL, task_id text NOT NULL, assignment text NOT NULL, enabled boolean NOT NULL, fail_evidence boolean NOT NULL DEFAULT false);
CREATE FUNCTION c34_tenant.lp(v text) RETURNS bytea LANGUAGE sql IMMUTABLE STRICT SET search_path=pg_catalog AS $$ SELECT int2send(octet_length(v)::smallint)||convert_to(v,'UTF8') $$;
REVOKE ALL ON FUNCTION c34_tenant.lp(text) FROM PUBLIC;
CREATE FUNCTION c34_tenant.lock_scope(a text,p text) RETURNS TABLE(ns bytea,projection bytea,can_create boolean,can_reject boolean,eligible boolean,fail_evidence boolean,config text,instance text,task text,assignment text,policy_revision bigint)
LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE actor c34_tenant.actors%ROWTYPE; tenant c34_tenant.project_tenants%ROWTYPE; policy c34_tenant.policy%ROWTYPE; source c34_tenant.sources%ROWTYPE;
BEGIN
 SELECT * INTO actor FROM c34_tenant.actors WHERE actors.actor=a FOR SHARE;
 IF NOT FOUND OR NOT actor.enabled OR actor.project_id<>p THEN RAISE EXCEPTION 'scope denied'; END IF;
 SELECT * INTO tenant FROM c34_tenant.project_tenants WHERE organization_id=actor.organization_id AND project_id=p FOR SHARE;
 IF NOT FOUND OR NOT tenant.enabled THEN RAISE EXCEPTION 'scope denied'; END IF;
 SELECT pol.* INTO policy FROM c34_tenant.policy pol WHERE pol.actor=a FOR SHARE;
 IF NOT FOUND OR NOT policy.can_read THEN RAISE EXCEPTION 'read denied'; END IF;
 ns:=convert_to('NXNS0001','UTF8')||int2send(3::smallint)||c34_tenant.lp('record-created-only')||c34_tenant.lp(tenant.tenant_id)||c34_tenant.lp(actor.workload);
 -- Project source lock happens in lock_sources AFTER Runtime capacity/request.
 projection:=c34_tenant.lp(a)||c34_tenant.lp(actor.workload)||c34_tenant.lp(actor.organization_id)||c34_tenant.lp(tenant.tenant_id)||c34_tenant.lp(p)||int8send(actor.revision)||int8send(1::bigint)||int8send(tenant.revision)||c34_tenant.lp('fixture-policy')||int8send(policy.revision);
 can_create:=policy.can_create AND NOT policy.requires_approval AND NOT policy.requires_independent;can_reject:=policy.can_reject;policy_revision:=policy.revision;RETURN NEXT;
END $$;
REVOKE ALL ON FUNCTION c34_tenant.lock_scope(text,text) FROM PUBLIC;
CREATE FUNCTION c34_tenant.lock_sources(p text) RETURNS SETOF c34_tenant.sources LANGUAGE sql SECURITY DEFINER SET search_path=pg_catalog AS $$ SELECT * FROM c34_tenant.sources WHERE project_id=p FOR SHARE $$;
REVOKE ALL ON FUNCTION c34_tenant.lock_sources(text) FROM PUBLIC;
GRANT USAGE ON SCHEMA c34_tenant TO nexora_c35_runtime_owner;
GRANT EXECUTE ON FUNCTION c34_tenant.lock_scope(text,text),c34_tenant.lock_sources(text),c34_tenant.lp(text) TO nexora_c35_runtime_owner;
CREATE FUNCTION c34_tenant.set_actor_enabled(a text,expected bigint,value boolean) RETURNS bigint LANGUAGE plpgsql SET search_path=pg_catalog AS $$
DECLARE next_revision bigint;BEGIN UPDATE c34_tenant.actors SET enabled=value,revision=revision+1 WHERE actor=a AND revision=expected RETURNING revision INTO next_revision;IF NOT FOUND THEN RAISE EXCEPTION 'actor revision conflict';END IF;RETURN next_revision;END $$;
CREATE FUNCTION c34_tenant.set_project_enabled(org text,p text,expected bigint,value boolean) RETURNS bigint LANGUAGE plpgsql SET search_path=pg_catalog AS $$
DECLARE next_revision bigint;BEGIN UPDATE c34_tenant.project_tenants SET enabled=value,revision=revision+1 WHERE organization_id=org AND project_id=p AND revision=expected RETURNING revision INTO next_revision;IF NOT FOUND THEN RAISE EXCEPTION 'tenant revision conflict';END IF;RETURN next_revision;END $$;
CREATE FUNCTION c34_tenant.set_policy(a text,expected bigint,r boolean,c boolean,reject_allowed boolean,approval_required boolean,independent_required boolean) RETURNS bigint LANGUAGE plpgsql SET search_path=pg_catalog AS $$
DECLARE next_revision bigint;BEGIN UPDATE c34_tenant.policy SET can_read=r,can_create=c,can_reject=reject_allowed,requires_approval=approval_required,requires_independent=independent_required,revision=revision+1 WHERE actor=a AND revision=expected RETURNING revision INTO next_revision;IF NOT FOUND THEN RAISE EXCEPTION 'policy revision conflict';END IF;RETURN next_revision;END $$;
CREATE FUNCTION c34_tenant.set_source_state(p text,expected_config text,expected_assignment text,value boolean,evidence_failure boolean) RETURNS void LANGUAGE plpgsql SET search_path=pg_catalog AS $$
BEGIN UPDATE c34_tenant.sources SET enabled=value,fail_evidence=evidence_failure WHERE project_id=p AND configuration=expected_config AND assignment=expected_assignment;IF NOT FOUND THEN RAISE EXCEPTION 'source reference conflict';END IF;END $$;
REVOKE ALL ON FUNCTION c34_tenant.set_actor_enabled(text,bigint,boolean),c34_tenant.set_project_enabled(text,text,bigint,boolean),c34_tenant.set_policy(text,bigint,boolean,boolean,boolean,boolean,boolean),c34_tenant.set_source_state(text,text,text,boolean,boolean) FROM PUBLIC;
RESET ROLE;
SET LOCAL ROLE nexora_c35_runtime_owner;
CREATE FUNCTION c34_runtime.scope_namespace(a text,p text) RETURNS bytea LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE v bytea;BEGIN SELECT ns INTO v FROM c34_tenant.lock_scope(a,p);RETURN v;END $$;
CREATE FUNCTION c34_runtime.issue(a text,p text,t bytea,g bytea) RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE scope record;cap c34_runtime.capacity%ROWTYPE;
BEGIN
 SELECT * INTO scope FROM c34_tenant.lock_scope(a,p);IF NOT scope.can_create THEN RAISE EXCEPTION 'issue denied';END IF;
 IF octet_length(t)<>32 OR octet_length(g)<>32 THEN RAISE EXCEPTION 'invalid token';END IF;
 SELECT * INTO cap FROM c34_runtime.capacity WHERE singleton FOR UPDATE;
 IF EXISTS(SELECT 1 FROM c34_runtime.requests WHERE namespace=scope.ns AND token=t AND project_id<>p) THEN RAISE EXCEPTION 'request unavailable';END IF;
 IF EXISTS(SELECT 1 FROM c34_runtime.requests WHERE namespace=scope.ns AND token=t AND project_id=p) THEN RETURN;END IF;
 IF cap.retained_slots>=1000 THEN RAISE EXCEPTION 'capacity';END IF;
 INSERT INTO c34_runtime.requests(namespace,token,project_id,disposition,session_generation,metadata) VALUES(scope.ns,t,p,'Issued',g,''::bytea);
 UPDATE c34_runtime.capacity SET retained_slots=retained_slots+1,reserved_bytes=reserved_bytes+65536 WHERE singleton;
END $$;
CREATE FUNCTION c34_runtime.inspect(a text,p text,t bytea,i bytea,g bytea) RETURNS TABLE(state text,ns bytea,projection bytea,eligible boolean,can_write boolean,policy_rev bigint,run_id bytea,event_id bytea,evidence bytea,prepare bytea)
LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE scope record;r c34_runtime.requests%ROWTYPE;source c34_tenant.sources%ROWTYPE;expected bytea;
BEGIN
 SELECT * INTO scope FROM c34_tenant.lock_scope(a,p);
 PERFORM 1 FROM c34_runtime.capacity WHERE singleton FOR UPDATE;
 SELECT * INTO r FROM c34_runtime.requests WHERE namespace=scope.ns AND token=t AND project_id=p FOR UPDATE;
 IF NOT FOUND OR r.project_id<>p OR r.session_generation<>g THEN RAISE EXCEPTION 'request unavailable';END IF;
 IF r.canonical_intent IS NOT NULL AND r.canonical_intent<>i THEN RAISE EXCEPTION 'intent conflict';END IF;
 state:=r.disposition;ns:=scope.ns;policy_rev:=scope.policy_revision;
 IF state<>'Issued' THEN
  run_id:=r.run_id;event_id:=r.evidence_id;prepare:=r.witness_prepare_sha256;
  SELECT e.evidence_and_local_receipt INTO evidence FROM c34_runtime.evidence e WHERE e.evidence_id=r.evidence_id;
  SELECT ru.frozen_projection INTO projection FROM c34_runtime.runs ru WHERE ru.run_id=r.run_id;RETURN NEXT;RETURN;
 END IF;
 IF NOT scope.can_create THEN RAISE EXCEPTION 'create denied';END IF;
 SELECT * INTO source FROM c34_tenant.lock_sources(p);
 IF NOT FOUND THEN RAISE EXCEPTION 'source unavailable';END IF;
 expected:=convert_to('NXRI0001','UTF8')||int2send(6::smallint)||c34_tenant.lp('record-created-only')||c34_tenant.lp(p)||c34_tenant.lp(source.instance_id)||c34_tenant.lp(source.configuration)||c34_tenant.lp(source.task_id)||c34_tenant.lp(source.assignment);
 IF i<>expected THEN RAISE EXCEPTION 'pinned source mismatch';END IF;
 eligible:=source.enabled;can_write:=source.enabled OR scope.can_reject;
 IF NOT can_write THEN RAISE EXCEPTION 'rejection recording denied';END IF;
 projection:=convert_to('NXAT0001','UTF8')||int4send(1)||int4send(1)||scope.projection||c34_tenant.lp(source.instance_id)||c34_tenant.lp(source.configuration)||c34_tenant.lp(source.task_id)||c34_tenant.lp(source.assignment)||c34_tenant.lp('kernel-account+owner-binding')||c34_tenant.lp('not-required-by-exact-policy')||c34_tenant.lp('local-db+host-witness-v1')||g;
 RETURN NEXT;
END $$;
CREATE FUNCTION c34_runtime.finish(a text,p text,t bytea,i bytea,g bytea,rid bytea,eid bytea,seq bigint,prep bytea) RETURNS TABLE(disposition integer,evidence bytea)
LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE v record;src c34_tenant.sources%ROWTYPE;projection_hash bytea;presence bytea;runvalue bytea;tm bigint;
BEGIN
 SELECT * INTO v FROM c34_runtime.inspect(a,p,t,i,g);
 IF v.state<>'Issued' THEN RAISE EXCEPTION 'already finalized';END IF;
 IF octet_length(rid)<>32 OR octet_length(eid)<>32 OR octet_length(prep)<>32 OR seq<=0 THEN RAISE EXCEPTION 'invalid receipt';END IF;
 disposition:=CASE WHEN v.eligible THEN 1 ELSE 2 END;
 projection_hash:=CASE WHEN v.eligible THEN sha256(v.projection) ELSE decode(repeat('00',32),'hex') END;
 presence:=CASE WHEN v.eligible THEN decode('01','hex')||rid ELSE decode('00','hex') END;
 runvalue:=CASE WHEN v.eligible THEN rid ELSE NULL END;
 tm:=(extract(epoch FROM clock_timestamp())*1000000)::bigint;
 -- Namespace contains binary length fields: length-prefix bytes, never UTF8 decode.
 evidence:=convert_to('NXEV0001','UTF8')||eid||int2send(octet_length(v.ns)::smallint)||v.ns||t||decode(CASE WHEN v.eligible THEN '01' ELSE '02' END,'hex')||presence||sha256(i)||projection_hash||c34_tenant.lp(CASE WHEN v.eligible THEN 'created' ELSE 'source-ineligible' END)||c34_tenant.lp('fixture-policy')||int8send(v.policy_rev)||g||int8send(seq)||prep||c34_tenant.lp('local-db+host-witness-v1')||int8send(tm)||int8send(tm)||c34_tenant.lp('local-primary+coordinator-observation');
 IF v.eligible THEN INSERT INTO c34_runtime.runs VALUES(rid,v.ns,t,'Created',1,v.projection,eid);END IF;
 SELECT * INTO src FROM c34_tenant.lock_sources(p);IF src.fail_evidence THEN RAISE EXCEPTION 'controlled evidence failure';END IF;
 INSERT INTO c34_runtime.evidence VALUES(eid,v.ns,t,runvalue,evidence,prep);
 UPDATE c34_runtime.requests SET disposition=CASE WHEN v.eligible THEN 'Accepted' ELSE 'Rejected' END,canonical_intent=i,intent_sha256=sha256(i),run_id=runvalue,evidence_id=eid,witness_prepare_sha256=prep WHERE namespace=v.ns AND token=t;
 RETURN NEXT;
END $$;
REVOKE ALL ON ALL FUNCTIONS IN SCHEMA c34_runtime FROM PUBLIC;
GRANT USAGE ON SCHEMA c34_runtime TO nexora_c35_admission;
GRANT EXECUTE ON FUNCTION c34_runtime.scope_namespace(text,text),c34_runtime.issue(text,text,bytea,bytea),c34_runtime.inspect(text,text,bytea,bytea,bytea),c34_runtime.finish(text,text,bytea,bytea,bytea,bytea,bytea,bigint,bytea) TO nexora_c35_admission;
CREATE FUNCTION c34_runtime.snapshot(a text,p text) RETURNS TABLE(token bytea,intent bytea,state text,run_id bytea,event_id bytea,evidence bytea,prepare bytea) LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE scope record;BEGIN
 SELECT * INTO scope FROM c34_tenant.lock_scope(a,p);
 PERFORM 1 FROM c34_runtime.capacity WHERE singleton FOR UPDATE;
 RETURN QUERY SELECT r.token,r.canonical_intent,r.disposition,r.run_id,r.evidence_id,e.evidence_and_local_receipt,r.witness_prepare_sha256 FROM c34_runtime.requests r LEFT JOIN c34_runtime.evidence e ON e.evidence_id=r.evidence_id WHERE r.namespace=scope.ns AND r.project_id=p ORDER BY r.token LIMIT 1001;
END $$;
REVOKE ALL ON FUNCTION c34_runtime.snapshot(text,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION c34_runtime.snapshot(text,text) TO nexora_c35_admission;
RESET ROLE;
COMMIT;
