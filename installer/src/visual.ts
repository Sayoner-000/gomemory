import { readFileSync } from 'node:fs';
import { stripVTControlCharacters } from 'node:util';
import { terminalMode } from './core.js';

interface Palette {name:string; primary:string; secondary:string; text:string; muted:string; background:string; warning:string; error:string; logo:string[]}
const palettes = JSON.parse(readFileSync(new URL('./assets/console-themes.json', import.meta.url), 'utf8')) as Record<string, Palette>;
const mascot = (file:string) => readFileSync(new URL(`./assets/terminal/${file}`, import.meta.url), 'utf8').trimEnd();
// Mascota en medios bloques con color por píxel; la misma que muestra el binario.
const mascots = {
  dark: mascot('mascota-dark.ans'), light: mascot('mascota-light.ans'),
  dark256: mascot('mascota-dark-256.ans'), light256: mascot('mascota-light-256.ans'),
};

// Igual que console.trueColor en Go: sin pista fiable se usan 256 colores.
export function trueColor(env:NodeJS.ProcessEnv): boolean {
  const colorterm=(env.COLORTERM ?? '').trim().toLowerCase();
  if (colorterm==='truecolor' || colorterm==='24bit') return true;
  if (env.WT_SESSION) return true;
  return ['iTerm.app','WezTerm','vscode','ghostty'].includes(env.TERM_PROGRAM ?? '');
}

export function mascotFor(env:NodeJS.ProcessEnv): string {
  const light=theme(env).name==='light';
  if (trueColor(env)) return light ? mascots.light : mascots.dark;
  return light ? mascots.light256 : mascots.dark256;
}

export function theme(env:NodeJS.ProcessEnv): Palette {
  const rawBackground=env.COLORFGBG?.split(';').at(-1) ?? '';
  const background=/^[+-]?\d+$/.test(rawBackground) ? Number(rawBackground) : Number.NaN;
  const inferred = [7,15].includes(background) ? 'light' : 'dark';
  const requested=(env.GOMEMORY_THEME ?? '').trim().toLowerCase();
  const selected=['dark','light','matrix'].includes(requested) ? requested : inferred;
  return palettes[selected]!;
}

export function ink(text:string, hex:string, enabled:boolean): string {
  if (!enabled) return text;
  const n = Number.parseInt(hex.slice(1), 16);
  return `\x1b[38;2;${n>>16};${(n>>8)&255};${n&255}m${text}\x1b[0m`;
}

export function welcome(width:number, env:NodeJS.ProcessEnv, color:boolean): string {
  const p = theme(env);
  const name = ink('go',p.secondary,color)+ink('Memory',p.text,color);
  if (width < 78 || !color) return `${name} · Instalar`;
  // Salto inicial: intro() de clack prefija solo la primera línea y descuadraría la mascota.
  return `\n${mascotFor(env)}\n\n${name} · Memoria persistente para agentes de código`;
}

// La revelación es breve y cancelable; los informes y errores siempre son inmediatos.
export async function reveal(text:string, write:(text:string)=>void, motion:boolean, signal:AbortSignal): Promise<void> {
  if (!motion) { write(text); return; }
  for (const character of Array.from(stripVTControlCharacters(text))) {
    if (signal.aborted) throw new Error('Instalación cancelada');
    write(character);
    await new Promise<void>(resolve => setTimeout(resolve, 6));
  }
}

export function processMode(noMotion:boolean) {
  const mode = terminalMode({stdinTTY:!!process.stdin.isTTY, stdoutTTY:!!process.stdout.isTTY, width:process.stdout.columns ?? 80, env:process.env});
  return {...mode, motion:mode.motion && !noMotion};
}
