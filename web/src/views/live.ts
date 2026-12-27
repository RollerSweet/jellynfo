/* Live now */
import { set } from '../lib/app.svelte';
import { atOnce, pv, stack } from '../lib/charts';
import { DAY, hm, NOW, SIX, TODAY, upTo } from '../lib/clock';
import { CK, epTxt, LIVE, type Live, type Play } from '../lib/model';
import { pick } from '../lib/query';
import { cap, dur, gb, mb, P, pl, sum, uniq } from '../lib/words';
import { whyOf } from '../lib/why';
import { rows, toHistory } from './shared';

const CODECS: Record<string, string> = {
  h264: 'H.264',
  avc: 'H.264',
  hevc: 'HEVC',
  h265: 'HEVC',
  av1: 'AV1',
  vp9: 'VP9',
  mpeg2video: 'MPEG-2',
  mpeg4: 'MPEG-4',
  vc1: 'VC-1',
  aac: 'AAC',
  ac3: 'Dolby Digital',
  eac3: 'Dolby Digital Plus',
  truehd: 'TrueHD',
  dts: 'DTS',
  flac: 'FLAC',
  mp3: 'MP3',
  opus: 'Opus',
  vorbis: 'Vorbis',
  alac: 'ALAC',
};
/* the size in front, as in "1080p H.264", is written separately */
export const codec = (c?: string) => {
  const x = (c || '').replace(/^(\d+K|\d+p|SD)\b ?/, '');
  return CODECS[x.toLowerCase()] || x;
};
/* 1080p from the width, since wide films have fewer lines */
export const res = (w = 0, h = 0) => {
  const x = Math.max(w, Math.round((h * 16) / 9));
  return !x
    ? ''
    : x > 5000
      ? '8K'
      : x > 2700
        ? '4K'
        : x > 2000
          ? '1440p'
          : x > 1400
            ? '1080p'
            : x > 1000
              ? '720p'
              : x > 760
                ? '576p'
                : '480p';
};
export const sound = (n = 0) => (n > 7 ? '7.1' : n > 5 ? '5.1' : n === 2 ? 'stereo' : n === 1 ? 'mono' : n ? `${n} channels` : '');

/* what the file is and what arrives, in a few words */
export function path(s: { k: string; m: number }, x: Live['stream']) {
  const to = x.to || {},
    music = s.k === 'music',
    vid = [res(x.width, x.height), x.hdr, codec(x.video)].filter(Boolean).join(' '),
    aud = [codec(x.audio), sound(x.channels)].filter(Boolean).join(' '),
    tr = s.m === 2;
  const vOut = !tr || to.videoDirect ? vid : [res(to.width || x.width, to.height || x.height), codec(to.video)].filter(Boolean).join(' '),
    aOut = !tr || to.audioDirect ? aud : [codec(to.audio), sound(x.channels)].filter(Boolean).join(' ');
  return {
    from: music ? aud || 'Audio' : vid || 'Video',
    fromS: music ? '' : aud,
    out: music ? aOut || 'Audio' : vOut || vid || 'Video',
    outS: music ? '' : aOut,
    rIn: x.bitrate ? mb(x.bitrate / 1e6) : '',
    rOut: (tr && to.bitrate) || x.bitrate ? mb(((tr && to.bitrate) || x.bitrate || 0) / 1e6) : '',
    rate: ((tr && to.bitrate) || x.bitrate || 0) / 1e6,
  };
}

export function card(s: Play) {
  const L = s.L!,
    x = L.stream || {},
    left = Math.max(0, (L.runtime - L.position) / 60),
    p = path(s, x),
    tr = s.m === 2,
    to = x.to || {};
  const more: [string, string][] = [];
  const add = (k: string, v?: string | false | null) => v && more.push([k, v]);
  add('Subtitles', x.subtitle);
  add('Language', x.language);
  add('Version', x.version);
  add('File type', x.container?.toUpperCase());
  if (tr) {
    add('Converting speed', to.fps ? `${Math.round(to.fps)} frames a second` : '');
    add('Converted by', to.hardware && !/^none$/i.test(to.hardware) ? `Graphics chip (${to.hardware.toUpperCase()})` : 'Processor');
    add('Converted so far', to.done ? P(to.done) : '');
  }
  add('App', s.D.app);
  add('Address', L.ip);
  return {
    s,
    id: s.id,
    t: s.T,
    face: pv(s.P),
    item: s.e || s.T.i,
    n: s.k === 'music' && s.nm ? s.nm : s.T.n,
    k: CK[s.k],
    w: P(s.b),
    paused: !!s.paused,
    dev: s.D.n,
    meta:
      s.k === 'show'
        ? [epTxt(s), s.nm].filter(Boolean).join(' · ')
        : s.k === 'music'
          ? [s.nm ? s.T.n : '', s.T.by].filter(Boolean).join(', ')
          : s.T.y
            ? String(s.T.y)
            : '',
    at: dur(L.position / 60),
    len: L.runtime ? dur(L.runtime / 60) : '',
    ends: !L.runtime ? '' : s.paused ? `${dur(left)} left` : `Ends ${hm(NOW + left)}`,
    place: s.net ? 'Away from home' : 'At home',
    since: `Started ${hm(s.st)}`,
    ...p,
    how: tr ? 'Transcoded' : s.m === 1 ? 'Repacked' : 'Sent as it is',
    tr,
    why: tr ? uniq((L.reasons || []).map((r) => whyOf(r)[1])).join(', ') || s.why : '',
    done: tr && to.done ? P(to.done) : '',
    more,
  };
}

export const cards = () => LIVE.map(card);
export function summary() {
  const c = LIVE.map(card),
    tn = c.filter((x) => x.tr).length,
    tot = sum(
      c.filter((x) => !x.paused),
      (x) => x.rate,
    ),
    rem = LIVE.filter((s) => s.net).length;
  return {
    n: c.length,
    h1: c.length
      ? `${pl(c.length, 'stream')}, ${tn ? (tn === c.length ? (tn === 1 ? 'transcoding' : 'all transcoding') : tn === 1 ? 'one of them transcoding' : tn + ' of them transcoding') : 'none transcoding'}`
      : 'Nothing is playing right now',
    sub: c.length
      ? [
          tot ? `${mb(tot)} leaving the server in all, about ${gb((tot * 3600) / 8000)} an hour.` : '',
          rem ? `${rem === 1 ? 'One stream is' : rem + ' streams are'} away from home.` : 'Everyone is at home.',
        ]
          .filter(Boolean)
          .join(' ')
      : 'As soon as somebody presses play, the stream shows up here by itself.',
  };
}
/* streams at the same time, from the start of the viewing day */
export function once() {
  const today = pick({ a: TODAY, b: TODAY }),
    a0 = TODAY * DAY + SIX,
    st = 15,
    till = Math.max(a0 + 18 * 60, Math.ceil((NOW - a0) / 60) * 60 + a0),
    vals = atOnce(today, a0, Math.min(a0 + DAY, till), st),
    tot = (o: Record<string, number>) => sum(Object.values(o), (x) => x),
    top = Math.max(0, ...vals.map(tot));
  const go = () => toHistory({ range: 'd' + TODAY, hv: 'day', gd: TODAY })();
  const v = stack(
    vals.map((o, i) => {
      const m = a0 + i * st;
      return { o, t: upTo(hm(m), hm(m + st)), x: m % 180 === 0 ? hm(m) : '', go };
    }),
    {
      f: (n) => pl(n, 'stream'),
      th: 'Time',
      n: 3,
      min: 3,
      ns: { st: top > 12 ? 5 : 2, top: Math.max(4, Math.ceil(top / (top > 12 ? 5 : 2)) * (top > 12 ? 5 : 2)) },
      tw: 'at once',
      nw: 'playing',
    },
  );
  return { v, sub: top ? `Most at once so far: ${top}` : 'Nothing was played today yet' };
}
export function finished() {
  const l = pick({ a: TODAY, b: TODAY })
    .filter((s) => !s.live)
    .sort((x, y) => y.end - x.end);
  return { rows: rows(l, 7), n: l.length ? `${pl(l.length, 'play')} since ${hm(SIX)}` : 'Nothing yet', all: toHistory({ range: '0' }) };
}
export { cap, set };
