import { mkdir, copyFile } from 'node:fs/promises';
const target = new URL('../dist/assets/', import.meta.url);
await mkdir(new URL('terminal/', target), { recursive: true });
const files = ['console-themes.json', ...['dark', 'light', 'dark-256', 'light-256'].map(v => `terminal/mascota-${v}.ans`)];
for (const file of files) {
  await copyFile(new URL(`../../assets/${file}`, import.meta.url), new URL(file, target));
}
