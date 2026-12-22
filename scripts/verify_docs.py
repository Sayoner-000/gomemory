"""Valida las guías de gomemory sin modificar el árbol ni consultar la red."""
import argparse
import re
from html.parser import HTMLParser
from pathlib import Path
from urllib.parse import unquote, urlsplit


class Page(HTMLParser):
    def __init__(self, source):
        super().__init__()
        self.ids = set()
        self.links = []
        self.feed(source)
        self.close()

    def handle_starttag(self, tag, attrs):
        for key, value in attrs:
            if key == 'id':
                self.ids.add(value)
            elif key in ('href', 'src') and value:
                self.links.append(value)


def check(root, tag=None):
    errors = []
    docs = root / 'docs'
    go = (root / 'version/version.go').read_text(encoding='utf-8')
    match = re.search(r'^var Version = "(\d+\.\d+\.\d+)"', go, re.M)
    if not match:
        return ['version/version.go: se esperaba una versión X.Y.Z']
    version = match[1]
    expected = 'v' + version
    if tag is not None and tag != expected:
        errors.append(f'Tag {tag}: version/version.go indica {expected}')
    series = expected.rsplit('.', 1)[0]
    names = {f'{name}_GOMEMORY-{series}.html' for name in
             ('Guia-Rapida-HCD', 'Guia-SDD_HCD', 'Guia-Tecnica')}
    names.update(('Guia-Explicacion-Developers-GOMEMORY.html',
                  'Manual-Referencia-Developers-GOMEMORY.html'))
    actual = {p.name for p in docs.glob('*.html') if p.is_file()}
    for name in sorted(names - actual):
        errors.append(f'Falta docs/{name}')
    for name in sorted(actual - names):
        errors.append(f'Edición no prevista: docs/{name}')

    pages = {}
    links = []
    for name in sorted(names & actual):
        path = docs / name
        source = path.read_text(encoding='utf-8')
        page = pages[path] = Page(source)
        links.extend((path, link) for link in page.links)
        # Las capturas y las versiones probadas son históricas, no la portada.
        body, _, rest = source.partition('id="historial-versiones"')
        history, _, closing = rest.partition('</section>')
        body += '\n' + closing
        labels = set()
        for line in body.splitlines():
            if 'Versiones probadas' in line:
                continue
            visible = re.sub(r'<[^>]+>', ' ', line.partition('se capturaron con')[0])
            labels.update(re.findall(r'gomemory\s+v?(\d+\.\d+\.\d+)', visible))
        if labels != {version}:
            errors.append(f'{name}: se esperaba gomemory {version}, aparece {sorted(labels)}')
        latest = re.search(r'<dt><strong>(v[\d.]+)</strong>', history)
        if not latest or latest[1] != expected:
            errors.append(f'{name}: el historial debe empezar por {expected}')

    index = (docs / 'README.md').read_text(encoding='utf-8')
    release = f'https://github.com/Sayoner-000/gomemory/releases/tag/{expected}'
    if f'[gomemory {expected}]({release})' not in index:
        errors.append(f'docs/README.md: falta el enlace a {expected}')
    for name in sorted(names):
        if f']({name})' not in index:
            errors.append(f'docs/README.md: falta el enlace a {name}')
    for path in [root / 'README.md', *docs.glob('*.md')]:
        source = path.read_text(encoding='utf-8')
        for link in re.findall(r'\]\(([^\s)]+\.html(?:[?#][^\s)]*)?)\)', source):
            links.append((path, link))
    for path, link in links:
        url = urlsplit(link)
        if url.scheme or url.netloc:
            continue
        target = (path.parent / unquote(url.path)).resolve() if url.path else path
        if not target.is_relative_to(root) or not target.is_file():
            errors.append(f'{path.name}: destino inexistente o fuera del repositorio: {link}')
        elif url.fragment and target in pages and unquote(url.fragment) not in pages[target].ids:
            errors.append(f'{path.name}: ancla inexistente: {link}')
    return errors


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tag', help='Tag de publicación, por ejemplo v2.74.0')
    problems = check(Path(__file__).resolve().parents[1], parser.parse_args().tag)
    if problems:
        raise SystemExit('\n'.join(problems))
    print('Guías HTML, versiones y enlaces locales correctos.')
