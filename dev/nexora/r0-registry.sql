-- C33 owner-approved registry DDL; contains no account/scope fixtures.
-- Apply only to an explicitly approved fresh registry database, never C32 probe DB.
BEGIN;
CREATE ROLE nexora_identity_owner NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
CREATE ROLE nexora_scope_owner NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
CREATE ROLE nexora_registry_reader NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
CREATE SCHEMA r0_identity AUTHORIZATION nexora_identity_owner;
CREATE SCHEMA r0_scope AUTHORIZATION nexora_scope_owner;
REVOKE ALL ON SCHEMA r0_identity, r0_scope FROM PUBLIC;
SET LOCAL ROLE nexora_identity_owner;
CREATE TABLE r0_identity.account_bindings (
 os_uid bigint NOT NULL CHECK (os_uid BETWEEN 0 AND 4294967295),
 os_gid bigint NOT NULL CHECK (os_gid BETWEEN 0 AND 4294967295),
 operator_id text NOT NULL CHECK (octet_length(operator_id) BETWEEN 1 AND 256),
 workload_id text NOT NULL CHECK (octet_length(workload_id) BETWEEN 1 AND 256),
 revision bigint NOT NULL CHECK (revision > 0),
 enabled boolean NOT NULL,
 PRIMARY KEY (os_uid, os_gid)
);
REVOKE ALL ON r0_identity.account_bindings FROM PUBLIC;
GRANT USAGE ON SCHEMA r0_identity TO nexora_registry_reader;
GRANT SELECT ON r0_identity.account_bindings TO nexora_registry_reader;
RESET ROLE;
SET LOCAL ROLE nexora_scope_owner;
CREATE TABLE r0_scope.memberships (
 operator_id text NOT NULL CHECK (octet_length(operator_id) BETWEEN 1 AND 256),
 workload_id text NOT NULL CHECK (octet_length(workload_id) BETWEEN 1 AND 256),
 organization_id text NOT NULL CHECK (octet_length(organization_id) BETWEEN 1 AND 256),
 project_id text NOT NULL CHECK (octet_length(project_id) BETWEEN 1 AND 256),
 revision bigint NOT NULL CHECK (revision > 0),
 enabled boolean NOT NULL,
 PRIMARY KEY (operator_id, workload_id)
);
REVOKE ALL ON r0_scope.memberships FROM PUBLIC;
GRANT USAGE ON SCHEMA r0_scope TO nexora_registry_reader;
GRANT SELECT ON r0_scope.memberships TO nexora_registry_reader;
RESET ROLE;
COMMIT;
