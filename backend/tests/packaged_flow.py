"""POSIX integration against an extracted native package, with Node and npm on PATH."""
from contextlib import contextmanager
import hashlib
import json
import os
from pathlib import Path
import signal
import socket
import subprocess
import sys
import tempfile
import time


import psutil


def stop_tree(p):
    # js-debug's watchdog and the backend's npm jobs have their own groups.
    try:
        children = psutil.Process(p.pid).children(recursive=True) if p.poll() is None else []
    except psutil.NoSuchProcess:
        children = []
    try:
        os.killpg(p.pid, signal.SIGKILL)
    except ProcessLookupError:
        pass  # The entire group already exited.
    for child in reversed(children):
        try:
            child.kill()
        except psutil.NoSuchProcess:
            pass  # Already stopped with its group.
    p.wait(timeout=3)
    _, alive = psutil.wait_procs(children, timeout=3)
    assert not [c.pid for c in alive if c.status() != psutil.STATUS_ZOMBIE]


@contextmanager
def process(command, cwd):
    def timeout(*_):
        raise TimeoutError(command[0])

    p = subprocess.Popen(command, cwd=cwd, start_new_session=True,
                         stdin=subprocess.PIPE, stdout=subprocess.PIPE)
    old = signal.signal(signal.SIGALRM, timeout)
    remaining = signal.alarm(30)
    try:
        yield p
    finally:
        signal.alarm(0)
        try:
            stop_tree(p)
        finally:
            p.stdin.close()
            p.stdout.close()
            signal.signal(signal.SIGALRM, old)
            signal.alarm(remaining)


def frame(message):
    data = json.dumps(message).encode()
    return b'Content-Length: %d\r\n\r\n' % len(data) + data


def receive(reader):
    size = 0
    for _ in range(16):
        line = reader.readline(4096)
        if not line:
            raise EOFError('unexpected protocol EOF')
        if line == b'\r\n':
            break
        if line.lower().startswith(b'content-length:'):
            size = int(line.split(b':')[1])
    else:
        raise ValueError('oversized header')
    assert 0 < size <= 8 << 20
    return json.loads(reader.read(size))


class Session:
    def __init__(self, endpoint):
        self.socket = socket.create_connection(endpoint, timeout=8)
        self.reader = self.socket.makefile('rb')
        self.seq = 0
        self.pending = []

    def __enter__(self):
        return self

    def __exit__(self, *_):
        self.reader.close()
        self.socket.close()

    def send(self, **msg):
        self.seq += 1
        self.socket.sendall(frame(dict(seq=self.seq, **msg)))
        return self.seq

    def request(self, command, **args):
        return self.send(type='request', command=command, arguments=args)

    def wait(self, **match):
        # Responses and events may arrive in either order, including initialized
        # before launch completes. Never discard a future synchronization point.
        for _ in range(256):
            for i, msg in enumerate(self.pending):
                if all(msg.get(k) == v for k, v in match.items()):
                    return self.pending.pop(i)
            msg = receive(self.reader)
            if msg['type'] == 'response' and not msg['success']:
                raise AssertionError((msg['command'], msg.get('message')))
            if msg.get('event') != 'output':
                self.pending.append(msg)
        raise TimeoutError(match)

    def response(self, seq):
        return self.wait(type='response', request_seq=seq).get('body', {})

    def configure(self, command, config, app):
        caps = self.response(self.request('initialize', adapterID='pwa-node', pathFormat='path',
                                          linesStartAt1=True, columnsStartAt1=True,
                                          supportsStartDebuggingRequest=True))
        assert caps['supportsConfigurationDoneRequest']
        launch = self.request(command, **config)
        self.wait(event='initialized')
        self.response(self.request('setBreakpoints', source=dict(path=str(app)),
                                   breakpoints=[dict(line=2)]))
        self.response(self.request('configurationDone'))
        self.response(launch)


def debug(root, adapter, app):
    launch = adapter['launch']
    proc = launch['process']
    assert proc['launch'] == dict(kind='systemCommand', commands=['node'])
    assert launch['transport'] == 'tcpAnnounced'
    cmd = ['node', *(a.replace('${pluginDir}', str(root)) for a in proc['arguments'])]
    with process(cmd, app.parent) as p:
        endpoint = launch['endpoint']
        assert endpoint['stream'] == 'stdout' and endpoint['value'] == 'hostPort'
        line = p.stdout.readline(512).decode().strip()
        assert line.startswith(endpoint['prefix']), line
        host, port = line[len(endpoint['prefix']):].split(':')
        assert host == '127.0.0.1' and 0 < int(port) <= 65535
        address = (host, int(port))
        config = dict(adapter['configurations']['launch']['arguments'],
                      program=str(app), cwd=str(app.parent))
        with Session(address) as parent:
            parent.configure('launch', config, app)
            reverse = parent.wait(type='request', command='startDebugging')
            args = reverse['arguments']
            with Session(address) as child:
                parent.send(type='response', command='startDebugging', success=True,
                            request_seq=reverse['seq'])
                child.configure(args['request'], args['configuration'], app)
                stop = child.wait(event='stopped')['body']
                assert stop['reason'] == 'breakpoint', stop
                thread = stop['threadId']
                top = child.response(child.request('stackTrace', threadId=thread))['stackFrames'][0]
                assert Path(top['source']['path']).samefile(app) and top['line'] == 2, top
                value = child.response(child.request('evaluate', expression='answer',
                                                     frameId=top['id'], context='watch'))
                assert value['result'] == '42', value
                child.response(child.request('continue', threadId=thread))
                child.wait(event='terminated')
            parent.wait(event='terminated')
        assert (app.parent / 'done').read_text() == '42'


def build(root, manifest, ws):
    provider = manifest['buildSystems'][0]['provider']
    cmd = [root / provider['launch']['path'], *provider['arguments']]
    with process(cmd, ws) as p:
        seq = 0
        logs = []

        def rpc(method, params, notify=False):
            nonlocal seq
            seq += 1
            msg = dict(jsonrpc='2.0', method=method, params=params)
            if not notify:
                msg['id'] = seq
            if method.startswith('lithe/build/'):
                params.update(root='.', buildSystemID='npm', operationID=str(seq))
            p.stdin.write(frame(msg))
            p.stdin.flush()
            while not notify:
                reply = receive(p.stdout)
                if reply.get('method') == 'lithe/log':
                    logs.append(reply['params'])
                if reply.get('id') == seq:
                    assert 'result' in reply, reply
                    return reply['result']

        rpc('initialize', dict(processId=os.getpid(), rootUri=ws.as_uri(), capabilities=dict(
            experimental=dict(litheBuild=dict(versions=[0, 1]), litheLogging=dict(versions=[0])))))
        rpc('initialized', {}, True)
        model = rpc('lithe/build/model', {})
        task = next(t for t in model['tasks'] if t['name'] == 'build')
        result = rpc('lithe/build/execute', dict(task=task['template'], modelTask=task))
        assert result['exitCode'] == 0 and (ws / 'built').is_file(), result
        discovery = rpc('lithe/build/discoverTests', {})
        test, = discovery['tests']
        result = rpc('lithe/build/test', dict(suite=test['suite'], case=test['case']))
        assert result['exitCode'] == 0 and (ws / 'tested').is_file(), result
        target, = model['targets']
        plan = rpc('lithe/build/prepareRun', dict(run='launch', target=target))
        assert plan['executable'] == dict(kind='command', value='npm')
        with process(['npm', *plan['arguments']], ws / plan['workingDirectory']) as run:
            output, _ = run.communicate(timeout=10)
            assert run.returncode == 0 and b'run complete' in output, output
        rpc('shutdown', None)
        rpc('exit', None, True)
        assert p.wait(timeout=3) == 0
        assert [x['operation'] for x in logs if x['operation'].startswith('lithe/build/')] == [
            'lithe/build/execute', 'lithe/build/test', 'lithe/build/prepareRun'], logs


def snapshot(root):
    return {p: hashlib.sha256(p.read_bytes()).digest() for p in root.rglob('*') if p.is_file()}


def main(root):
    manifest = json.loads((root / 'plugin.json').read_text())
    before = snapshot(root)
    with tempfile.TemporaryDirectory(prefix='node workflow ') as tmp:
        ws = Path(tmp).resolve()
        (ws / 'package.json').write_text(json.dumps(dict(scripts={
            'build': 'node build.js', 'test': 'node test.js', 'start': 'node run.js'})))
        (ws / 'build.js').write_text("require('fs').writeFileSync('built', 'ok')")
        (ws / 'test.js').write_text("require('fs').copyFileSync('built', 'tested')")
        (ws / 'run.js').write_text("require('fs').readFileSync('tested'); console.log('run complete')")
        start = time.monotonic()
        build(root, manifest, ws)
        print('build, discovery, test, run and SDK logs passed', time.monotonic() - start)
        for ext, annotation in [('js', ''), ('ts', ': number')]:
            app = ws / ('breakpoint.' + ext)
            app.write_text(f'const answer{annotation} = 42;\n'
                           "require('fs').writeFileSync('done', String(answer));\n")
            start = time.monotonic()
            debug(root, manifest['debugAdapters'][0], app)
            (ws / 'done').unlink()
            print(ext, 'parent + child breakpoint, evaluate and continue passed', time.monotonic() - start)
    assert snapshot(root) == before
    print('package unchanged')


if __name__ == '__main__':
    main(Path(sys.argv[1]).resolve(strict=True))
