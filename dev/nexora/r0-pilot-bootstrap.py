#!/usr/bin/env python3
"""Explicit fresh C38 bootstrap; no replace, delete, repair or old-state reuse.

Only fixed resources and qualified image are supported. All source grants start
disabled. Credentials and certificate material remain in the new private root.
"""
import argparse
import hashlib
import io
import ipaddress
import json
import os
from pathlib import Path
import re
import secrets
import socket
import struct
import subprocess
import tarfile
import time

IMAGE = 'postgres@sha256:1d6abd16ad973dafeeb84abca29efe4eb195656139832eb2b968452a092c9d71'
SERVICE = 'nexora-postgres-r0-pilot-1'
INIT = 'nexora-r0-pilot-init-20261217'
VOLUME = 'nexora_r0_pilot_data'
NETWORK = 'nexora_r0_pilot_host'
OWNER_NAMES = ['security', 'scope', 'definition', 'assignment', 'runtime']
DBS = ['nexora_r0_pilot', 'nexora_r0_pilot_test']
HERE = Path(__file__).resolve().parent

def run(args, data=None, timeout=60):
    result = subprocess.run(args, input=data, capture_output=True, timeout=timeout)
    if result.returncode:
        # Never echo SQL or private tool diagnostics through the public console.
        raise RuntimeError('command failed: ' + args[0] + ' exit=' + str(result.returncode))
    return result.stdout

def write(path, data):
    with path.open('xb') as f:
        os.chmod(path, 0o600)
        f.write(data)
        f.flush()
        os.fsync(f.fileno())

def copy_data(container, files):
    buf = io.BytesIO()
    with tarfile.open(fileobj=buf, mode='w') as archive:
        for name, data in files.items():
            assert '/' not in name and name not in ('.', '..')
            item = tarfile.TarInfo(name)
            item.uid = item.gid = 999
            item.mode = 0o600
            item.size = len(data)
            archive.addfile(item, io.BytesIO(data))
    run(['docker', 'cp', '-a', '-', container + ':/var/lib/postgresql/data'], buf.getvalue())

def sql(database, text):
    return run(['docker', 'exec', '-i', '--user', '999:999', SERVICE,
                'psql', '-X', '-h', '/tmp', '-v', 'ON_ERROR_STOP=1', '-U', 'postgres', '-d', database], text.encode())

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('private_root', type=Path)
    args = parser.parse_args()
    root = args.private_root
    if not root.is_absolute() or root.exists() or root.parent.resolve() != root.parent:
        raise RuntimeError('NEW canonical private root required')
    for args in (['docker', 'ps', '-a', '--format', '{{.Names}}'],
                 ['docker', 'volume', 'ls', '--format', '{{.Name}}'],
                 ['docker', 'network', 'ls', '--format', '{{.Name}}']):
        existing = run(args).decode().splitlines()
        if any(name in existing for name in [SERVICE, INIT, VOLUME, NETWORK]):
            raise RuntimeError('named resource collision; no changes made')
    info = json.loads(run(['docker', 'image', 'inspect', IMAGE]))[0]
    if info['Architecture'] != 'arm64' or info['Os'] != 'linux' or info['Id'].split(':')[-1] != IMAGE.split(':')[-1]:
        raise RuntimeError('exact admitted image identity required')
    root.mkdir(mode=0o700)
    for name in ['state', 'test-state', 'socket', 'test-socket', 'certs']:
        (root / name).mkdir(mode=0o700)
    cert = root / 'certs'
    run(['openssl', 'req', '-x509', '-newkey', 'rsa:3072', '-nodes', '-days', '1',
         '-subj', '/CN=NEXORA-C38-local-CA', '-keyout', str(cert / 'ca.key'),
         '-out', str(cert / 'ca.pem'), '-addext', 'basicConstraints=critical,CA:TRUE',
         '-addext', 'keyUsage=critical,keyCertSign,cRLSign'])
    run(['openssl', 'req', '-new', '-newkey', 'rsa:3072', '-nodes', '-subj', '/CN=127.0.0.1',
         '-keyout', str(cert / 'server.key'), '-out', str(cert / 'server.csr')])
    write(cert / 'server.ext', b'subjectAltName=IP:127.0.0.1\nbasicConstraints=CA:FALSE\nkeyUsage=digitalSignature,keyEncipherment\nextendedKeyUsage=serverAuth\n')
    run(['openssl', 'x509', '-req', '-in', str(cert / 'server.csr'), '-CA', str(cert / 'ca.pem'),
         '-CAkey', str(cert / 'ca.key'), '-set_serial', '1', '-days', '1',
         '-extfile', str(cert / 'server.ext'), '-out', str(cert / 'server.pem')])
    for path in cert.iterdir():
        os.chmod(path, 0o600)
    run(['docker', 'volume', 'create', '--label', 'org.nexora.c38=new-created-only-pilot', VOLUME])
    run(['docker', 'run', '--pull', 'never', '--name', INIT, '--network', 'none', '--user', '999:999',
         '--read-only', '--cap-drop', 'ALL', '--security-opt', 'no-new-privileges', '--memory', '512m',
         '--cpus', '1', '--pids-limit', '128', '--tmpfs', '/tmp:rw,noexec,nosuid,nodev,size=32m',
         '--mount', 'type=volume,src=' + VOLUME + ',dst=/var/lib/postgresql/data',
         '--entrypoint', '/usr/lib/postgresql/17/bin/initdb', IMAGE,
         '-D', '/var/lib/postgresql/data', '--auth-local=peer', '--auth-host=reject',
         '--encoding=UTF8', '--locale=C', '--no-instructions'])
    config = b"""listen_addresses='*'
unix_socket_directories='/tmp'
ssl=on
ssl_cert_file='server.pem'
ssl_key_file='server.key'
ssl_min_protocol_version='TLSv1.3'
ssl_max_protocol_version='TLSv1.3'
password_encryption='scram-sha-256'
max_connections=16
shared_buffers='64MB'
fsync=on
synchronous_commit=on
full_page_writes=on
log_statement='none'
log_min_error_statement='panic'
log_error_verbosity='terse'
"""
    hba = b'local all postgres peer\nlocal all all reject\nhost all all all reject\n'
    copy_data(INIT, {'postgresql.conf': config, 'pg_hba.conf': hba,
                     'server.pem': (cert / 'server.pem').read_bytes(), 'server.key': (cert / 'server.key').read_bytes()})
    run(['docker', 'compose', '-p', 'nexora', '-f', str(HERE / 'compose.r0-pilot.yaml'),
         'up', '-d', '--no-build', '--pull', 'never', 'postgres-r0-pilot'])
    # Readiness is local peer only; no externally admitted identity is active.
    for _ in range(50):
        ready = subprocess.run(['docker', 'exec', '--user', '999:999', SERVICE, 'pg_isready', '-h', '/tmp'], capture_output=True)
        if ready.returncode == 0:
            break
        time.sleep(0.1)
    else:
        raise RuntimeError('database readiness failed; preserve resources')
    inspection = json.loads(run(['docker', 'inspect', SERVICE]))[0]
    port = int(inspection['NetworkSettings']['Ports']['5432/tcp'][0]['HostPort'])
    # Obtain the translated peer from a rejected actual startup; never guess HBA /32.
    payload = struct.pack('!I', 196608) + b'user\0postgres\0database\0postgres\0\0'
    with socket.create_connection(('127.0.0.1', port), timeout=3) as connection:
        connection.sendall(struct.pack('!I', len(payload) + 4) + payload)
        reply = connection.recv(4096).decode(errors='replace')
    match = re.search(r'host "([0-9.]+)"', reply)
    if not match:
        raise RuntimeError('translated host could not be proven')
    peer = str(ipaddress.IPv4Address(match.group(1)))
    passwords = {name: secrets.token_hex(32) for name in ['admit', 'admin', 'test']}
    setup = ''.join('CREATE ROLE nexora_r0p_' + name + '_owner NOLOGIN;\n' for name in OWNER_NAMES)
    setup += ''.join("CREATE ROLE nexora_r0p_" + name + " LOGIN PASSWORD '" + secret + "' NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS;\n" for name, secret in passwords.items())
    setup += ''.join('CREATE DATABASE ' + db + ';\nREVOKE ALL ON DATABASE ' + db + ' FROM PUBLIC;\n' for db in DBS)
    setup += 'GRANT CONNECT ON DATABASE nexora_r0_pilot TO nexora_r0p_admit,nexora_r0p_admin;\nGRANT CONNECT ON DATABASE nexora_r0_pilot_test TO nexora_r0p_test,nexora_r0p_admin;\n'
    sql('postgres', setup)
    schema = (HERE / 'r0-pilot-schema.sql').read_text()
    seed = """INSERT INTO r0_security.bindings VALUES(501,20,'operator_local_pilot_01','workload_r0_cli_01',1,false);
INSERT INTO r0_security.policies VALUES('operator_local_pilot_01','workload_r0_cli_01','created-only/1',1,false,false,false,false,true,true);
INSERT INTO r0_scope.memberships VALUES('operator_local_pilot_01','workload_r0_cli_01','organization_local_pilot_01','tenant_local_pilot_01','project_r0_pilot_01',1,false);
INSERT INTO r0_definition.instances VALUES('project_r0_pilot_01','definition_created_only_01','instance_created_only_01','configuration/r0-pilot/1',1,false);
INSERT INTO r0_assignment.assignments VALUES('project_r0_pilot_01','task_record_created_only_01','assignment/r0-pilot/1','instance_created_only_01','configuration/r0-pilot/1',1,false);
"""
    for db in DBS:
        sql(db, 'REVOKE CREATE ON SCHEMA public FROM PUBLIC;\n' + schema)
        sql(db, seed)
    hba = b'local all postgres peer\nlocal all all reject\n' + (
        'hostssl nexora_r0_pilot nexora_r0p_admit,nexora_r0p_admin ' + peer + '/32 scram-sha-256\n'
        'hostssl nexora_r0_pilot_test nexora_r0p_test,nexora_r0p_admin ' + peer + '/32 scram-sha-256\n'
        'host all all all reject\n').encode()
    copy_data(SERVICE, {'pg_hba.conf': hba})
    run(['docker', 'kill', '--signal', 'HUP', SERVICE])
    ca = (cert / 'ca.pem').read_text()
    der = run(['openssl', 'x509', '-in', str(cert / 'ca.pem'), '-outform', 'DER'])
    for name in ['admit', 'admin', 'test']:
        settings = dict(port=port, password=passwords[name], ca_pem=ca, ca_sha256=hashlib.sha256(der).hexdigest(),
                        state_root=str(root / ('test-state' if name == 'test' else 'state')),
                        socket_root=str(root / ('test-socket' if name == 'test' else 'socket')), peer_uid=501, peer_gid=20)
        write(root / (name + '.json'), json.dumps(settings).encode())
    # Test-only admin settings never become an actual-pilot test credential.
    settings['password'] = passwords['admin']
    write(root / 'test-admin.json', json.dumps(settings).encode())
    write(root / 'resource-manifest.json', json.dumps(dict(image=IMAGE, container=SERVICE, port=port, peer=peer,
          source_schema_sha256=hashlib.sha256(schema.encode()).hexdigest(), grants='disabled')).encode())
    print('Fresh C38 resources created; source grants DISABLED; private settings retained at', root)

if __name__ == '__main__':
    os.umask(0o077)
    main()
