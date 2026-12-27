/* What the files in the library are, and how the library grew. Fetched when a page asks for it, and again when titles change. */
import { get } from './api';
import { LIBS, ME, type Kind } from './model';

export interface Part {
  lib: number;
  k: string;
  n: number;
  z: number;
}
export interface Files {
  picture: Part[];
  video: Part[];
  audio: Part[];
  hdr: Part[];
  container: Part[];
  growth: { m: number; lib: number; n: number; z: number }[];
  days: { d: string; lib: number; t: number; n: number; z: number }[];
}

const box = $state<{ d: Files | null }>({ d: null });
let asked = '';
export function files(): Files | null {
  const v = ME?.versions.titles || '0',
    d = box.d;
  if (asked !== v) {
    asked = v;
    get('api/data/files?v=' + encodeURIComponent(v)).then(
      (x) => (box.d = x),
      () => (asked = ''),
    );
  }
  return d;
}
export const kindOfLib = (id: number): Kind | null => {
  const l = LIBS.find((x) => x.id === id);
  return !l ? null : l.kind === 'movies' ? 'movie' : l.kind === 'tvshows' ? 'show' : l.kind === 'music' ? 'music' : 'other';
};
