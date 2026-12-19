import { mount } from 'svelte';
import { polyfillCountryFlagEmojis } from 'country-flag-emoji-polyfill';
import countryFlagFont from 'country-flag-emoji-polyfill/dist/TwemojiCountryFlags.woff2?url';
import './app.css';
import App from './App.svelte';

// WebView2 on Windows lacks country flag glyphs (it shows two letters instead).
// The bundled font only covers flag code points via unicode-range.
polyfillCountryFlagEmojis('Twemoji Country Flags', countryFlagFont);

const app = mount(App, {
  target: document.getElementById('app')!,
});

export default app;
