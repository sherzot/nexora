#!/usr/bin/env python3
"""Explicit staged provisioning; never starts/recreates a Docker resource."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import secrets
import ssl
import subprocess

CONTAINER = 'nexora-postgres-r0-pilot-1'
IMAGE = 'sha256:1d6abd16ad973dafeeb84abca29efe4eb195656139832eb2b968452a092c9d71'
SCHEMA = Path(__file__).with_name('r1-pilot-schema.sql')
FIXTURES = {
    'marker': ('Reply with exactly: NEXORA_R1_READY', 'NEXORA_R1_READY'),
    'copy': ('Copy exactly this word, with no other text: orchard', 'orchard'),
    'extract': ('From red, blue, green, return only the second word.', 'blue'),
    'label': ('Classify the input as TEXT. Reply with exactly TEXT and no other characters. Input: hello', 'TEXT'),
    'count': ('Return only the number of items in this list: apple, pear, plum', '3'),
}


def write(path, value):
    data = value if isinstance(value, bytes) else (json.dumps(value, indent=2) + '\n').encode()
    fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW, 0o600)
    with os.fdopen(fd, 'wb') as f:
        f.write(data)
        f.flush()
        os.fsync(f.fileno())
    fd = os.open(Path(path).parent, os.O_RDONLY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)


def run(args, data=None):
    p = subprocess.run(args, input=data, stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=30)
    if p.returncode:
        raise RuntimeError('command failed; private diagnostics withheld: ' + args[0])
    return p.stdout


def sql(db, statement):
    return run(['docker', 'exec', '-i', '--user', '999:999', CONTAINER, 'psql', '-X', '-h', '/tmp', '-U', 'postgres', '-d', db, '-At', '-v', 'ON_ERROR_STOP=1'], statement.encode()).decode().strip()


def quote(value):
    return "'" + value.replace("'", "''") + "'"


def checked_container():
    c = json.loads(run(['docker', 'inspect', CONTAINER]))[0]
    if c['Image'] != IMAGE or c['State']['Status'] != 'running':
        raise RuntimeError('exact qualified container must already be running; no automatic start')
    ports = c['NetworkSettings']['Ports']['5432/tcp']
    if len(ports) != 1 or ports[0]['HostIp'] != '127.0.0.1':
        raise RuntimeError('exact loopback publication required')
    return int(ports[0]['HostPort'])


def verify_tls(port, old, root):
    # Go's already-qualified x509/TLS implementation preserves the same CA/IP
    # verification as R1 connections; no Python compatibility downgrade is used.
    settings = {key:old[key] for key in ['ca_pem','ca_sha256','peer_uid','peer_gid']}
    settings.update(port=port, password=secrets.token_hex(32), database='nexora_r0_pilot', state_root=str(root/'private'), socket_root=str(root/'qualification'))
    preflight = root/'private'/('tls-preflight-'+secrets.token_hex(6)+'.json')
    write(preflight,settings)
    reply=json.loads(run([str(root/'bin/r1-admin'),'verify-tls',str(preflight),'en']))
    review_path=root/'tls-renewal-review.json'
    cert_path=Path.home()/'Documents/nexora-c38-20261217/private/certs/server.pem'
    if review_path.exists():
        review=json.loads(review_path.read_text())
        if review.get('status')!='APPLIED_REVIEWED' or review.get('keys_unchanged') is not True:
            raise RuntimeError('TLS renewal needs reviewed applied disposition')
        cert_path=root/review['new_server_certificate']
        ca_der=ssl.PEM_cert_to_DER_cert(old['ca_pem'])
        if hashlib.sha256(ca_der).hexdigest()!=review['new_ca_sha256']:
            raise RuntimeError('renewed CA settings mismatch')
    expected=ssl.PEM_cert_to_DER_cert(cert_path.read_text())
    expected_hash=hashlib.sha256(expected).hexdigest()
    if reply.get('code')!='TLS_VERIFIED' or reply.get('certificate_sha256')!=expected_hash:
        raise RuntimeError('retained exact server identity mismatch')
    return expected_hash


def prepare(root):
    private = root / 'private'
    old = json.loads((Path.home() / 'Documents/nexora-c38-20261217/private/admit.json').read_text())
    port = checked_container()
    cert_hash = verify_tls(port, old, root)
    credentials = {name: secrets.token_hex(32) for name in ['admit', 'admin', 'test']}
    for name, database, role in [('actual', 'nexora_r0_pilot', 'admit'), ('test', 'nexora_r0_pilot_test', 'test')]:
        state = private / (name + '-state')
        state.mkdir(mode=0o700)
        short = Path('/private/tmp') / ('r1m-' + secrets.token_hex(6))
        short.mkdir(mode=0o700)
        value = {key: old[key] for key in ['ca_pem', 'ca_sha256', 'peer_uid', 'peer_gid']}
        value.update(port=port, password=credentials[role], database=database, state_root=str(state), socket_root=str(short))
        write(private / (name + '.json'), value)
        value = dict(value, password=credentials['admin'])
        write(private / ('admin-' + name + '.json'), value)
    write(private / 'role-secrets.json', credentials)
    write(root / 'provisioning-manifest.json', {'container': CONTAINER, 'image': IMAGE, 'port': port, 'server_sha256': cert_hash, 'source_schema_sha256': hashlib.sha256(SCHEMA.read_bytes()).hexdigest(), 'databases': ['nexora_r0_pilot_test', 'nexora_r0_pilot'], 'new_roles': ['nexora_r1m_' + x for x in ['security_owner', 'definition_owner', 'runtime_owner', 'admit', 'admin', 'test']], 'new_docker_resources': 0, 'sql_applied': False})


def current(root):
    manifest = json.loads((root / 'provisioning-manifest.json').read_text())
    actual_hash=hashlib.sha256(SCHEMA.read_bytes()).hexdigest()
    if actual_hash != manifest['source_schema_sha256']:
        amendment=json.loads((root/'source-schema-review.json').read_text())
        if amendment.get('status')!='TEST_SCHEMA_MATCHED' or amendment.get('prior_schema_sha256')!=manifest['source_schema_sha256'] or amendment.get('source_schema_sha256')!=actual_hash:
            raise RuntimeError('schema changed after review; exact successful test amendment required')
    settings = json.loads((root / 'private/actual.json').read_text())
    port = checked_container()
    expected_server=manifest['server_sha256']
    review_path=root/'tls-renewal-review.json'
    if review_path.exists():
        renewal=json.loads(review_path.read_text())
        if renewal.get('prior_server_sha256')!=manifest['server_sha256']:
            raise RuntimeError('TLS renewal prior manifest mismatch')
        expected_server=renewal['new_server_sha256']
    if port != settings['port'] or verify_tls(port, settings, root) != expected_server:
        raise RuntimeError('connection identity changed; explicit reviewed settings amendment required')


def provision(root, actual):
    current(root)
    db = 'nexora_r0_pilot' if actual else 'nexora_r0_pilot_test'
    if sql(db, "SELECT count(*) FROM pg_namespace WHERE nspname IN ('r1_security','r1_definition','r1_runtime')") != '0':
        raise RuntimeError('schema collision; no repair')
    if not actual:
        secrets_map = json.loads((root / 'private/role-secrets.json').read_text())
        statements = ['BEGIN;']
        for owner in ['security', 'definition', 'runtime']:
            statements.append('CREATE ROLE nexora_r1m_' + owner + '_owner NOLOGIN;')
        for name, secret in secrets_map.items():
            statements.append('CREATE ROLE nexora_r1m_' + name + ' LOGIN PASSWORD ' + quote(secret) + ' NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS;')
        statements += ['GRANT CONNECT ON DATABASE nexora_r0_pilot TO nexora_r1m_admit,nexora_r1m_admin;', 'GRANT CONNECT ON DATABASE nexora_r0_pilot_test TO nexora_r1m_test,nexora_r1m_admin;', 'COMMIT;']
        sql('postgres', '\n'.join(statements))
    else:
        qualification(root)
        verified_boundaries(root)
        if not (root / 'test-provisioned.json').is_file():
            raise RuntimeError('test provisioning must precede actual')
    sql(db, SCHEMA.read_text())
    if not actual:
        seed(root, False)
    # Add only exact new roles and existing exact SCRAM peer. Preserve full HBA.
    hba = run(['docker', 'exec', '--user', '999:999', CONTAINER, 'cat', '/var/lib/postgresql/data/pg_hba.conf'])
    write(root / 'private' / ('hba-before-' + ('actual' if actual else 'test') + '.conf'), hba)
    peers = {line.split()[3] for line in hba.decode().splitlines() if line.startswith('hostssl ') and 'scram-sha-256' in line and 'nexora_r0_pilot' in line}
    if len(peers) != 1:
        raise RuntimeError('exact existing SCRAM peer not unique')
    peer = peers.pop()
    role = 'nexora_r1m_admit' if actual else 'nexora_r1m_test'
    new_line = 'hostssl ' + db + ' ' + role + ',nexora_r1m_admin ' + peer + ' scram-sha-256\n'
    updated = new_line.encode() + hba
    write(root / 'private' / ('hba-after-' + ('actual' if actual else 'test') + '.conf'), updated)
    run(['docker', 'exec', '-i', '--user', '999:999', CONTAINER, 'sh', '-c', 'cat > /var/lib/postgresql/data/pg_hba.conf'], updated)
    sql('postgres', 'SELECT pg_reload_conf();')
    write(root / (('actual' if actual else 'test') + '-provisioned.json'), {'database': db, 'source_schema_sha256': hashlib.sha256(SCHEMA.read_bytes()).hexdigest(), 'grants_enabled': False})


def qualification(root, actual=True):
    if not actual:
        report = root / 'private/test-qualification.json'
        if not report.exists():
            write(report, {'status':'SYNTHETIC_TEST_ONLY','provider':'injected test receiver; no real-model qualification','actual_activation_permitted':False})
        return hashlib.sha256(report.read_bytes()).hexdigest()
    report = root / 'qualification-q2/qualification.json'
    data = json.loads(report.read_text())
    if data.get('status') != 'PASS' or data.get('pass') is not True or data.get('synthetic_test_only') is not False:
        raise RuntimeError('live qualification PASS required')
    if data.get('model')!='qwen2.5-coder:1.5b' or data.get('digest')!='d7372fd828518a4d38b1eb196c673c31a85f2ed302b3d1e406c4c2d1b64a0668' or data.get('source_tree_sha256')!=source_identity():
        raise RuntimeError('qualification artifact/source identity mismatch')
    rows=data.get('cases',[])
    if len(rows)!=5 or {row.get('id') for row in rows}!=set(FIXTURES):
        raise RuntimeError('all five unique suitability fixtures required')
    for row in rows:
        prompt,expected=FIXTURES[row['id']]
        result=row.get('result',{})
        counts=[result.get('InputTokens'),result.get('OutputTokens')]
        if row.get('pass') is not True or row.get('prompt')!=prompt or row.get('expected')!=expected or row.get('error')!='' or result.get('Model')!=data['model'] or result.get('Effect')!='response_observed' or result.get('Attempted') is not True or result.get('Text','').strip()!=expected or any(type(n) is not int or n<0 for n in counts) or counts[1]>256:
            raise RuntimeError('qualified fixture result invalid')
    return hashlib.sha256(report.read_bytes()).hexdigest()


def source_identity():
    repo=SCHEMA.parents[2]
    paths=sorted([p for directory in ['cmd','internal'] for p in (repo/directory).rglob('*.go')]+[repo/'go.mod',repo/'go.sum',SCHEMA])
    records={str(p.relative_to(repo)):hashlib.sha256(p.read_bytes()).hexdigest() for p in paths}
    return hashlib.sha256(json.dumps(records,sort_keys=True,separators=(',',':')).encode()).hexdigest()


def verified_boundaries(root):
    data=json.loads((root/'acceptance-results.json').read_text())
    if data.get('source_tree_sha256')!=source_identity():
        raise RuntimeError('acceptance source identity mismatch')
    # A12 is the final demonstration, so it cannot be a provisioning prerequisite.
    for n in list(range(1,12))+[13,14]:
        criterion=data.get('criteria',{}).get('A%02d'%n,{})
        # A03's real-model journey is closed by A12 after activation. Before
        # activation require all independently verified SQL/HTTP prerequisites,
        # keeping the overall criterion PARTIAL rather than inventing PASS.
        if n==3 and criterion.get('status')=='PARTIAL':
            evidence=criterion.get('preactivation_evidence',{})
            required=['same_token_sql_arbitration','changed_material_conflict','single_post_adapter','claim_crash_no_redispatch']
            if set(evidence)==set(required):
                for key in required:
                    record=evidence[key]
                    if type(record) is not dict or set(record)!={'path','sha256'}:
                        raise RuntimeError('malformed A03 prerequisite evidence')
                    relative=Path(record['path'])
                    path=root/relative
                    if relative.is_absolute() or '..' in relative.parts or path.is_symlink() or not path.is_file() or path.resolve()!=path or hashlib.sha256(path.read_bytes()).hexdigest()!=record['sha256']:
                        raise RuntimeError('A03 prerequisite evidence identity mismatch')
                continue
        if criterion.get('status')!='PASS':
            raise RuntimeError('required isolated boundary criterion not closed: A%02d'%n)


def seed(root, actual):
    current(root)
    report_hash = qualification(root, actual)
    db = 'nexora_r0_pilot' if actual else 'nexora_r0_pilot_test'
    # Seed only from authentic retained parent rows, joined to their owner scope.
    parents = json.loads(sql(db, "SELECT json_agg(json_build_object('parent',encode(ru.run_id,'hex'),'projection',encode(ru.projection,'hex'),'operator',b.operator_id,'workload',b.workload,'tenant',s.tenant_id,'project',q.project_id)) FROM r0_runtime.runs ru JOIN r0_runtime.requests q USING(namespace,token) JOIN r0_security.bindings b ON b.uid=501 AND b.gid=20 JOIN r0_scope.memberships s ON s.operator_id=b.operator_id AND s.workload=b.workload AND s.project_id=q.project_id WHERE q.disposition='Accepted'"))
    if not parents:
        raise RuntimeError('authentic parent required')
    parents = sorted(parents, key=lambda p:p['parent'])[:1]
    first = parents[0]
    keys = ','.join(quote(first[k]) for k in ['operator', 'workload', 'tenant', 'project'])
    statements = ['BEGIN;', 'SET LOCAL ROLE nexora_r1m_security_owner;', 'INSERT INTO r1_security.policies(operator_id,workload,tenant_id,project_id,revision,basis) VALUES(' + keys + ",1,'r1-synthetic-text-v1');"]
    for parent in parents:
        if any(parent[k] != first[k] for k in ['operator','workload','tenant','project']):
            raise RuntimeError('multiple scopes require separate reviewed manifest')
        statements.append('INSERT INTO r1_security.bindings VALUES(' + keys + ",decode('" + parent['parent'] + "','hex'),'r1-local-text/1',decode('" + parent['projection'] + "','hex'),1,false);")
    statements += ['RESET ROLE;', 'SET LOCAL ROLE nexora_r1m_definition_owner;', "INSERT INTO r1_definition.configurations VALUES(true,'r1-local-text/1',1,'ollama-local','http://127.0.0.1:11434','qwen2.5-coder:1.5b','d7372fd828518a4d38b1eb196c673c31a85f2ed302b3d1e406c4c2d1b64a0668',4096,2048,256,16384,60,decode('" + report_hash + "','hex'));"]
    for name,(prompt,expected) in FIXTURES.items():
        statements.append("INSERT INTO r1_definition.fixtures VALUES(" + quote(name) + ",'r1-local-text/1',convert_to(" + quote(prompt) + ",'UTF8'),convert_to(" + quote(expected) + ",'UTF8'));")
    statements += ["INSERT INTO r1_definition.admission VALUES('r1-local-text/1',1,false);", 'RESET ROLE;', 'COMMIT;']
    sql(db, '\n'.join(statements))
    if not actual:
        write(root / 'private/test-parent.json', {'parent_run':'run_'+first['parent'],'execution_config':'r1-local-text/1'})
    write(root / (('actual' if actual else 'test') + '-seeded.json'), {'database':db,'qualification_sha256':report_hash,'synthetic_test_only':not actual,'grants_enabled':False})


def activate(root, actual):
    current(root)
    report_hash = qualification(root, actual)
    db = 'nexora_r0_pilot' if actual else 'nexora_r0_pilot_test'
    if actual:
        verified_boundaries(root)
        seed(root,True)
    elif not (root/'test-seeded.json').is_file():
        raise RuntimeError('disabled test seed required')
    # Explicit owner activation after disabled seeds have committed; no runtime Approval fabricated.
    sql(db, "BEGIN;SET LOCAL ROLE nexora_r1m_security_owner;UPDATE r1_security.policies SET revision=revision+1,can_execute=true,can_read=true,can_cancel=true,can_admin=true,approval_required=false,independent_required=false;UPDATE r1_security.bindings SET revision=revision+1,enabled=true;RESET ROLE;SET LOCAL ROLE nexora_r1m_definition_owner;UPDATE r1_definition.admission SET revision=revision+1,enabled=true;RESET ROLE;COMMIT;")
    write(root / (('actual' if actual else 'test') + '-activated.json'), {'database': db, 'qualification_sha256': report_hash, 'parent_count':1, 'runtime_session_opened': False})


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('stage', choices=['prepare','provision-test','provision-actual','activate-test','activate-actual'])
    parser.add_argument('root', type=Path)
    args = parser.parse_args()
    root = args.root.resolve(strict=True)
    if root != args.root or root.name != 'nexora-r1-m1-20261218' or root.stat().st_mode & 0o077:
        raise RuntimeError('exact private canonical evidence root required')
    if args.stage == 'prepare':
        prepare(root)
    elif args.stage.startswith('provision-'):
        provision(root,args.stage.endswith('actual'))
    else:
        activate(root,args.stage.endswith('actual'))
    print('Completed explicit stage:', args.stage)

if __name__ == '__main__':
    main()
