"""Check one packaged installer against its official Node.js archive, without executing it."""
import hashlib
import json
from pathlib import Path
import posixpath
import sys
import tarfile
import zipfile


def verify(package, downloads):
    with zipfile.ZipFile(package) as z:
        root, = {name.split('/')[0] for name in z.namelist()}
        manifest = json.loads(z.read(root + '/plugin.json'))
        assert b'MIT License' in z.read(root + '/js-debug/LICENSE')
        assert z.read(root + '/js-debug/src/dapDebugServer.js')
    assert manifest['requires']['commandInstallers'] == 1
    assert 'commands.install' in manifest['permissions']
    installer, = manifest['commandInstallers']
    assert installer['commands'] == ['node', 'npm'] and installer['buildProvider'] is True
    download = installer['download']
    artifacts = {(a['os'], a['arch']): a for a in download['artifacts']}
    assert len(download['artifacts']) == len(artifacts) == 6
    _, system, cpu = package.stem.rsplit('-', 2)
    os_name = {'darwin': 'macos', 'linux': 'linux', 'windows': 'windows'}[system]
    artifact = artifacts[os_name, {'arm64': 'arm64', 'x64': 'x86_64'}[cpu]]
    version = 'v' + download['version']
    platform = 'win' if system == 'windows' else system
    prefix = f'node-{version}-{platform}-{cpu}'
    kind = 'zip' if system == 'windows' else 'tar.gz'
    name = prefix + '.' + kind
    assert artifact['url'] == f'https://nodejs.org/dist/{version}/{name}'
    assert artifact['archive'] == kind and artifact['stripPrefix'] == prefix
    directory = installer['targets']['managed'].get('commandDirectory', '')
    archive = downloads / name
    digest = hashlib.sha256()
    with archive.open('rb') as source:
        for chunk in iter(lambda: source.read(1 << 20), b''):
            digest.update(chunk)
    assert digest.hexdigest() == artifact['sha256'], name
    if kind == 'zip':
        assert directory == ''
        with zipfile.ZipFile(archive) as z:
            assert all(path.startswith(prefix + '/') for path in z.namelist())
            for file in ('node.exe', 'npm.cmd', 'node_modules/npm/bin/npm-cli.js', 'LICENSE'):
                assert z.getinfo(prefix + '/' + file).file_size > 0
            assert b'npm-cli.js' in z.read(prefix + '/npm.cmd')
    else:
        assert directory == 'bin'
        with tarfile.open(archive) as tar:
            entries = {entry.name: entry for entry in tar}
            assert all(p == prefix or p.startswith(prefix + '/') for p in entries)
            assert entries[prefix + '/LICENSE'].size > 0
            assert entries[prefix + '/bin/node'].mode & 0o111
            npm = entries[prefix + '/bin/npm']
            assert npm.issym() and npm.linkname == '../lib/node_modules/npm/bin/npm-cli.js'
            for path, entry in entries.items():
                if entry.issym():
                    target = posixpath.normpath(posixpath.join(posixpath.dirname(path), entry.linkname))
                    assert target.startswith(prefix + '/') and target in entries, path
            assert entries[prefix + '/lib/node_modules/npm/bin/npm-cli.js'].mode & 0o111
    print(name, digest.hexdigest(), 'layout OK')


if __name__ == '__main__':
    verify(Path(sys.argv[1]), Path(sys.argv[2]))
