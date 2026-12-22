import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

from verify_docs import check


class ReleaseDocsTest(unittest.TestCase):
    def setUp(self):
        tmp = TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        docs = self.root / 'docs'
        docs.mkdir()
        (self.root / 'version').mkdir()
        (self.root / 'version/version.go').write_text('var Version = "3.1.2"')
        (self.root / 'README.md').touch()
        self.index = docs / 'README.md'
        index = '[gomemory v3.1.2](https://github.com/Sayoner-000/gomemory/releases/tag/v3.1.2)\n'
        self.html = ('<header>gomemory <span>v3.1.2</span></header>'
                     '<a href="#historial-versiones">Historial</a>\n'
                     '<section id="historial-versiones"><dt><strong>v3.1.2</strong></dt>'
                     '<dd>Anterior: gomemory 3.1.1</dd></section>')
        for name in ('Guia-Rapida-HCD_GOMEMORY-v3.1', 'Guia-SDD_HCD_GOMEMORY-v3.1',
                     'Guia-Tecnica_GOMEMORY-v3.1', 'Guia-Explicacion-Developers-GOMEMORY',
                     'Manual-Referencia-Developers-GOMEMORY'):
            (docs / f'{name}.html').write_text(self.html)
            index += f'[guía]({name}.html)\n'
        self.index.write_text(index)
        self.page = docs / 'Guia-Tecnica_GOMEMORY-v3.1.html'

    def test_version_and_tag(self):
        self.assertEqual(check(self.root, 'v3.1.2'), [])
        self.assertTrue(check(self.root, 'v3.1.3'))
        self.page.write_text(self.html.replace('3.1.2', '3.1.1', 1))
        self.assertTrue(check(self.root))

    def test_version_after_history(self):
        self.page.write_text(self.html + '\n<footer>gomemory 3.1.2</footer>')
        self.assertEqual(check(self.root), [])
        self.page.write_text(self.html + '\n<footer>gomemory 3.1.1</footer>')
        self.assertTrue(check(self.root))

    def test_duplicate_and_missing(self):
        self.page.with_name('Guia-Tecnica_GOMEMORY-v3.0.html').write_text(self.html)
        self.assertTrue(check(self.root))
        self.page.unlink()
        self.assertIn('Falta docs/' + self.page.name, check(self.root))

    def test_broken_links(self):
        self.page.write_text(self.html.replace('#historial-versiones', '#ausente'))
        self.assertTrue(check(self.root))
        self.page.write_text(self.html)
        (self.root / 'README.md').write_text('[guía](docs/ausente.html)')
        self.assertTrue(check(self.root))

    def test_index_and_history(self):
        self.index.write_text(self.index.read_text().replace('/tag/v3.1.2', '/tag/v3.1.1'))
        self.assertTrue(check(self.root))
        self.index.write_text(self.index.read_text().replace('/tag/v3.1.1', '/tag/v3.1.2'))
        self.page.write_text(self.html.replace('<strong>v3.1.2', '<strong>v3.1.1'))
        self.assertTrue(check(self.root))


if __name__ == '__main__':
    unittest.main()
