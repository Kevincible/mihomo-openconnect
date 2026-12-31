#!/usr/bin/env python3
"""Stage the pinned networking modules for CLI, CI and embedded builds."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile


OUTPUT = Path('.build/openconnect')
MODFILE = OUTPUT / 'patched.mod'
MODULES = (
    'github.com/sagernet/sing-openconnect',
    'github.com/metacubex/sing-wireguard',
    'github.com/metacubex/sing-tun',
    'github.com/metacubex/gvisor',
)


def patch_path(module):
    return Path('patches', module.rsplit('/', 1)[1] + '.patch')


def patch_hashes():
    return {module: hashlib.sha256(patch_path(module).read_bytes()).hexdigest() for module in MODULES}


def prepare():
    lock = json.loads(Path('upstream.lock.json').read_text())
    checksums = set(Path('go.sum').read_text().splitlines())
    hashes = patch_hashes()
    OUTPUT.parent.mkdir(exist_ok=True)
    manifest = {}
    with tempfile.TemporaryDirectory(dir=OUTPUT.parent) as directory:
        stage = Path(directory).resolve()
        modfile = '-modfile=' + str(stage / MODFILE.name)
        shutil.copyfile('go.mod', stage / MODFILE.name)
        shutil.copyfile('go.sum', stage / MODFILE.with_suffix('.sum').name)
        subprocess.run(['go', 'mod', 'download', modfile, *MODULES], check=True)
        replacements = []
        for module in MODULES:
            info = json.loads(subprocess.check_output(
                ['go', 'list', '-mod=readonly', modfile, '-m', '-json', module]))
            if info.get('Replace') or not info.get('Dir') or not info.get('Sum'):
                raise RuntimeError(f'expected an unmodified, checksummed module for {module}')
            version = info['Version']
            if module == 'github.com/sagernet/sing-openconnect' and version != lock['openconnect']['version']:
                raise RuntimeError('OpenConnect dependency differs from the lock file')
            if f"{module} {version} {info['Sum']}" not in checksums:
                raise RuntimeError(f'{module} {version} is missing from the pinned go.sum')

            name = module.rsplit('/', 1)[1]
            patch = patch_path(module).resolve()
            target = stage / name
            shutil.copytree(info['Dir'], target, ignore=shutil.ignore_patterns('.git', 'config.yaml'))
            # Module cache directories are read-only. Only change the private copy.
            subprocess.run(['chmod', '-R', 'u+w', target], check=True)
            subprocess.run(['git', 'apply', '--whitespace=error', patch], check=True, cwd=target,
                           env=dict(os.environ, GIT_CEILING_DIRECTORIES=str(stage)))
            # Keep the replacement paths stable in Go build metadata.
            replacements.append(f'-replace={module}=./{OUTPUT.as_posix()}/{name}')
            manifest[module] = {'version': version, 'sum': info['Sum'], 'patch_sha256': hashes[module]}
        subprocess.run(['go', 'mod', 'edit', modfile, *replacements], check=True)
        if OUTPUT.exists():
            shutil.rmtree(OUTPUT)
        stage.rename(OUTPUT)
    return manifest


if __name__ == '__main__':
    print(json.dumps(prepare(), indent=2))
