import { mount } from 'svelte';
import App from './App.svelte';
import { boot, setTheme } from './lib/app.svelte';
import './style.css';

let theme = 'dark';
try {
  theme = localStorage.getItem('jellynfo-theme') || 'dark';
} catch {
  /* private windows may refuse to remember */
}
setTheme(theme, false);
mount(App, { target: document.getElementById('app')! });
boot();
