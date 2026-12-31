import { mount } from 'svelte';
import '@fontsource/space-grotesk/400.css';
import '@fontsource/space-grotesk/700.css';
import './wall.css';
import Add from './Add.svelte';
import Review from './Review.svelte';
import Wall from './Wall.svelte';

// /wall/<code>[/<page>]
const [, , rawCode = '', page = ''] = location.pathname.split('/');
const code = rawCode.toUpperCase();
const target = document.getElementById('app')!;

const pages: Record<string, typeof Wall> = { add: Add, review: Review };
mount(pages[page] ?? Wall, { target, props: { code } });
