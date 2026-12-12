"""Opt-in host Core integration: python3 backend/tests/core_flow.py BACKEND CORE_SHARED_LIBRARY."""
import ctypes as c
import json
import os
from pathlib import Path
import shutil
import signal
import subprocess as sp
import sys
import tempfile
import hashlib

if len(sys.argv) != 3:
    sys.exit('usage: {} BACKEND CORE_SHARED_LIBRARY'.format(sys.argv[0]))
backend, library = (Path(p).resolve(strict=True) for p in sys.argv[1:])
repo = Path(__file__).resolve().parents[2]
lib = c.CDLL(str(library))
lib.lithe_core_execute_json.restype = c.c_void_p
lib.lithe_core_free_string.argtypes = [c.c_void_p]
manifest = json.loads((repo / 'plugin.json').read_text(encoding='utf-8'))
system = manifest['buildSystems'][0]
bid = system['id']


def core(command, **payload):
    req = dict(operationId='integration', command=command, payload=payload)
    ptr = lib.lithe_core_execute_json(json.dumps(req).encode())
    try:
        reply = json.loads(c.string_at(ptr))
    finally:
        lib.lithe_core_free_string(ptr)
    assert reply['ok'], (command, reply)
    data = reply['data']
    if payload.get('request',{}).get('projectCodeAllowed') is False:
        assert data['error']['code'] == 'plugin.build.untrustedWorkspace', data
        return data
    assert data.get('status', 'ok') in ('ok', 'saved'), (command, data)
    return data


def flow(ws, p):
    seq = 0
    def rpc(method, params, notify=False):
        nonlocal seq
        seq += 1
        frame = dict(jsonrpc='2.0', method=method, params=params)
        if not notify:
            frame['id'] = seq
        if method.split('/')[-1] in ('execute', 'prepareRun', 'prepareDebug', 'test'):
            params['operationID'] = str(seq)
        body = json.dumps(frame).encode()
        p.stdin.write('Content-Length: {}\r\n\r\n'.format(len(body)).encode() + body)
        p.stdin.flush()
        while not notify:
            size = 0
            while (line := p.stdout.readline()) != b'\r\n':
                assert line, ('unexpected EOF', method)
                if line.lower().startswith(b'content-length:'):
                    size = int(line.split(b':')[1])
            assert 0 < size <= 32 << 20
            msg = json.loads(p.stdout.read(size))
            if msg.get('id') == seq:
                assert 'result' in msg, (method, msg)
                return msg['result']

    def build(cmd, **args):
        request = args if cmd == 'runConfigurationPlan' else dict(root='.', workspaceRoot=str(ws), **args)
        return core('build.' + cmd, workspaceRoot=str(ws), manifest=manifest,
                    buildSystemID=bid, request=request)

    def invoke(cmd, **args):
        plan = build(cmd, projectCodeAllowed=True, **args)['plan']['provider']
        return rpc(plan['method'], plan['params'])

    rpc('initialize', dict(processId=os.getpid(), rootUri=ws.as_uri(), capabilities=dict(
        experimental=dict(litheBuild=dict(versions=[0, 1]), litheLogging=dict(versions=[0])))))
    rpc('initialized', {}, True)
    build('prepareRunPlan', projectCodeAllowed=False, run='launch', project=dict(name='app', path='.'), target=dict(name='app', path='.', tags=['application']))
    model = build('decodeModel', result=invoke('modelPlan'))['model']
    projects = {v['id']: v for v in model['projects']}
    runs = []
    for target in model['targets']:
        project = projects[target['projectID']]
        for run in system['run']:
            if not set(run['fromTargets']['tags']).intersection(target['tags']):
                continue
            ref = dict(pluginID=manifest['id'], buildSystemID=bid, root='.', run=run['id'],
                       projectID=project['id'], targetID=target['id'], execution=run.get('execution','application'), userArguments=[])
            runs.append(dict(projectPath=project['path'], name=target['name'], reference=ref))
    generated = core('runConfig.generate', root=str(ws), providerRuns=runs)['generated']['configurations']
    expected = 'start'
    assert [item['name'] for item in generated] == [expected], generated
    assert generated[0]['provider'] == 'build.provider'
    print(ws.name, 'generated:', expected, flush=True)
    def selection(obj):
        return {k: obj[k] for k in ('name','path','properties','tags') if k in obj}
    selection_args = dict(run=runs[0]['reference']['run'], project=selection(project), target=selection(target))
    plan = invoke('prepareRunPlan', **selection_args)
    launch = build('decodeRunPreparation', result=plan)['launch']
    assert launch['workingDirectory'] == '.' and launch['arguments'] == plan['arguments'], launch
    proc = sp.run([plan['executable']['value'], *plan['arguments']], cwd=ws, capture_output=True, timeout=20)
    assert proc.returncode == 0 and b'Hello, Lithe!' in proc.stdout, proc
    tests = invoke('testDiscoveryPlan')
    decoded = build('decodeTestDiscovery', result=tests)['discovery']['tests']
    assert len(decoded) == 1, decoded
    first = decoded[0]
    result = invoke('testPlan', suite=first['suite'], case=first['case'])
    assert result['exitCode'] == 0, result
    build('decodeDependencies', result=invoke('dependencyPlan'))
    values = {'field:script': 'start'}
    saved = core('runConfig.saveConfiguration', root=str(ws), provider='build.run-type',
                 runType=dict(pluginID=manifest['id'], buildSystemID=bid, type='launch'),
                 runTypePlugins=dict(plugins=[dict(manifest=manifest)]),
                 values=dict(name='Manual', workingDirectory='.', **values))
    for change in saved['changes']:
        file = (ws / change['path']).resolve()
        assert ws in file.parents and not file.exists()
        file.parent.mkdir(exist_ok=True, parents=True)
        file.write_text(change['content'])
    manual = build('runConfigurationPlan', configurationId=saved['id'], instances=[dict(root='.')], projectCodeAllowed=True)['plan']
    result = sp.run([bid, *manual['arguments']], cwd=ws, capture_output=True, timeout=20)
    assert result.returncode == 0 and b'Hello, Lithe!' in result.stdout, result
    print('launch + discovery:', tests['tests'], flush=True)
    rpc('shutdown', None)
    rpc('exit', None, True)
    assert p.wait(timeout=5) == 0


core('plugins.declarative.validate', manifest=manifest, hostCapabilities={k:[v] for k,v in manifest['requires'].items()})
def package_state():
    return {str(f):hashlib.sha256(f.read_bytes()).digest() for root in ['templates','grammars','l10n'] for f in (repo / root).rglob('*') if f.is_file()}


before = package_state()
for generator in manifest['projectGenerators']:
    with tempfile.TemporaryDirectory() as tmp:
        ws = Path(tmp).resolve() / ('sample ' + generator['id'])
        shutil.copytree(repo / generator['steps'][0]['source'], ws)
        if not backend.is_file() or not os.access(backend, os.X_OK):
            sys.exit('backend is not an executable file: {}'.format(backend))
        with sp.Popen([backend, '--build'], cwd=ws, stdin=sp.PIPE, stdout=sp.PIPE, start_new_session=True) as p:
            try:
                signal.signal(signal.SIGALRM, lambda *_: sys.exit('timeout'))
                signal.alarm(100)
                flow(ws, p)
            finally:
                signal.alarm(0)
                if p.poll() is None:
                    os.killpg(p.pid, signal.SIGKILL)

assert package_state() == before
