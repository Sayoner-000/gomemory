import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { stripVTControlCharacters } from 'node:util';
import { welcome, theme, ink, reveal } from '../dist/visual.js';

test('mascota fiel al asset compartido, por tema y profundidad de color', async () => {
  const read = async file => (await readFile(new URL(`../../assets/terminal/${file}`,import.meta.url),'utf8')).trimEnd();
  const cases = [
    [{GOMEMORY_THEME:'dark',COLORTERM:'truecolor'}, 'mascota-dark.ans'],
    [{GOMEMORY_THEME:'light',COLORTERM:'24bit'}, 'mascota-light.ans'],
    [{GOMEMORY_THEME:'dark',WT_SESSION:'1'}, 'mascota-dark.ans'],
    [{GOMEMORY_THEME:'dark'}, 'mascota-dark-256.ans'],
    [{GOMEMORY_THEME:'light'}, 'mascota-light-256.ans'],
    [{GOMEMORY_THEME:'matrix',COLORTERM:'truecolor'}, 'mascota-dark.ans'],
  ];
  for (const [env, file] of cases) {
    const text = welcome(80, env, true);
    assert.ok(text.includes(await read(file)), `${JSON.stringify(env)} debería usar ${file}`);
    assert.ok(text.startsWith('\n'), 'la mascota empieza en su propia línea');
  }
  assert.ok(stripVTControlCharacters(welcome(80,{COLORTERM:'truecolor'},true)).includes('Memoria persistente para agentes de código'));
  assert.equal(stripVTControlCharacters(welcome(40,{},false)),'goMemory · Instalar');
  assert.equal(stripVTControlCharacters(welcome(120,{},false)),'goMemory · Instalar');
});

test('la revelación sin movimiento preserva el texto completo de inmediato', async () => {
  const calls=[];
  await reveal('goMemory · 界',text=>calls.push(text),false,new AbortController().signal);
  assert.deepEqual(calls,['goMemory · 界']);
  assert.equal(theme({GOMEMORY_THEME:'matrix'}).name,'matrix');
});

test('C-002: mismos casos de resolución de tema que Go', async () => {
  const cases=JSON.parse(await readFile(new URL('../../assets/theme-resolution-cases.json',import.meta.url),'utf8'));
  for (const example of cases) assert.equal(theme(example.env).name,example.expected,example.name);
});
