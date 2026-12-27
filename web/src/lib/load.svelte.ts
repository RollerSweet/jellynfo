/* Small helpers for pages that read something from the server and change it. */
import { get } from './api';
import { say } from './app.svelte';

/* reads an address, keeps the answer, and can ask again */
export function loader<T = any>(path: string) {
  let v = $state.raw<T | null>(null),
    bad = $state('');
  const again = async () => {
    try {
      v = await get<T>(path);
      bad = '';
    } catch (e) {
      bad = e.message;
    }
  };
  again();
  return {
    get v() {
      return v;
    },
    get bad() {
      return bad;
    },
    again,
    clear: () => void (v = null),
  };
}
/* does something and says how it went; true when it worked */
export async function act(f: () => Promise<any>, done = ''): Promise<boolean> {
  try {
    await f();
    if (done) say(done);
    return true;
  } catch (e) {
    say(e.message, true);
    return false;
  }
}
export async function copy(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    say('Copied');
  } catch {
    say('Your browser does not allow copying here. Select the text and copy it yourself.', true);
  }
}
