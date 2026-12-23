import { test } from 'node:test';
import assert from 'node:assert/strict';
import { mkdtemp, readFile, writeFile, rm, mkdir, readdir } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { gzipSync, gunzipSync } from 'node:zlib';
import { c } from 'tar';
import { download, extractBinary, obtainBinary } from '../dist/bootstrap.js';
import { parseOptions, assetName } from '../dist/core.js';

test('TAR solo extrae el ejecutable, sin archivos adicionales', async () => {
  const root = await mkdtemp(join(tmpdir(),'gomemory-extract-'));
  try {
    const source = join(root,'source');
    const output = join(root,'output');
    await mkdir(source); await mkdir(output);
    await writeFile(join(source,'mem'),'native');
    await writeFile(join(source,'otro'),'ignore');
    const archive = join(root,'release.tar.gz');
    await c({gzip:true, file:archive, cwd:source},['mem','otro']);
    assert.equal(await readFile(await extractBinary(await readFile(archive),output),'utf8'),'native');
    assert.deepEqual((await readdir(output)).sort(),['mem','release.tar.gz']);
  } finally {await rm(root,{recursive:true,force:true})}
});

test('un checksum incorrecto no sustituye el binario instalado', async t => {
  const root = await mkdtemp(join(tmpdir(),'gomemory-checksum-'));
  const name = 'mem';
  const asset = assetName(process.platform,process.arch);
  await writeFile(join(root,name),'previous');
  t.mock.method(globalThis,'fetch', async url => {
    if (String(url).includes('api.github.com')) return new Response(JSON.stringify({tag_name:'v2.29.0'}));
    if (String(url).endsWith('checksums.txt')) return new Response('0'.repeat(64)+'  '+asset);
    return new Response('tampered');
  });
  try {
    await assert.rejects(obtainBinary(parseOptions(['--bin-dir',root]),()=>{}),/checksum/);
    assert.equal(await readFile(join(root,name),'utf8'),'previous');
    assert.deepEqual(await readdir(root),[name]);
  } finally {await rm(root,{recursive:true,force:true})}
});

// H-02 (auditoría 2026-10-17, ronda 2): el tamaño se acota antes de verificar
// el checksum, sin materializar una descarga sobredimensionada.
test('un Content-Length mayor que el tope falla sin leer el cuerpo ni escribir', async t => {
  const root = await mkdtemp(join(tmpdir(),'gomemory-size-'));
  let pulled = 0;
  t.mock.method(globalThis,'fetch', async url => {
    if (String(url).includes('api.github.com')) return new Response(JSON.stringify({tag_name:'v2.29.0'}));
    const body = new ReadableStream({pull(controller) {pulled++; controller.enqueue(new Uint8Array(1024))}});
    return new Response(body, {headers:{'content-length':String(1 << 30)}});
  });
  try {
    await assert.rejects(obtainBinary(parseOptions(['--bin-dir',root]),()=>{}),/máximo permitido/);
    // Archivo y checksums se piden en paralelo; cada stream precarga un bloque
    // al crearse. Más de eso sería leer el cuerpo pese al Content-Length.
    assert.ok(pulled <= 2, `leyó ${pulled} bloques pese al Content-Length`);
    assert.deepEqual(await readdir(root),[]);
  } finally {await rm(root,{recursive:true,force:true})}
});

test('sin Content-Length la lectura se corta al superar el tope', async t => {
  let pulled = 0;
  t.mock.method(globalThis,'fetch', async () => new Response(new ReadableStream({pull(controller) {pulled++; controller.enqueue(new Uint8Array(1024))}})));
  await assert.rejects(download('https://example.invalid/x',4096),/máximo permitido/);
  assert.ok(pulled < 10, `siguió leyendo: ${pulled} bloques`);
  t.mock.method(globalThis,'fetch', async () => new Response('dentro'));
  assert.equal(Buffer.from(await download('https://example.invalid/y',4096)).toString(),'dentro');
});

test('un ejecutable declarado por encima del tope no se extrae', async () => {
  const root = await mkdtemp(join(tmpdir(),'gomemory-bomb-'));
  try {
    const source = join(root,'source'), output = join(root,'output');
    await mkdir(source); await mkdir(output);
    await writeFile(join(source,'mem'),'binary');
    const archive = join(root,'release.tar.gz');
    await c({gzip:true, file:archive, cwd:source},['mem']);
    // Tamaño declarado en la cabecera ustar (campo octal en el offset 124) por
    // encima del tope, con el checksum de la cabecera recalculado.
    const tarball = Buffer.from(gunzipSync(await readFile(archive)));
    tarball.write('00777777777\0', 124, 'ascii');
    tarball.fill(' ', 148, 156);
    let sum = 0; for (let i = 0; i < 512; i++) sum += tarball[i];
    tarball.write(sum.toString(8).padStart(6,'0')+'\0 ', 148, 'ascii');
    // Sin el cuerpo real (>256 MB) tar corta por entrada truncada antes del
    // tope; lo que se exige es que nada llegue a extraerse.
    await assert.rejects(extractBinary(gzipSync(tarball),output),/tamaño máximo|TAR_BAD_ARCHIVE/);
    assert.deepEqual(await readdir(output),['release.tar.gz']);
  } finally {await rm(root,{recursive:true,force:true})}
});

test('cancelar antes de descargar no realiza peticiones ni escrituras', async t => {
  let calls = 0;
  t.mock.method(globalThis,'fetch', async () => {calls++; throw new Error('request')});
  const controller = new AbortController(); controller.abort();
  await assert.rejects(obtainBinary(parseOptions([]),()=>{},controller.signal));
  assert.equal(calls,0);
});

// HCD-134: sin Windows nativo no queda colocación especial; el reemplazo es
// un rename atómico y placeBinary desaparece de la API del módulo.
test('el módulo ya no expone placeBinary ni extracción ZIP', async () => {
  const mod = await import('../dist/bootstrap.js');
  assert.equal('placeBinary' in mod, false);
  assert.equal(extractBinary.length, 2);
});
