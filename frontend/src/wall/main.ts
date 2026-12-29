import { mount } from 'svelte';
import '@fontsource/space-grotesk/400.css';
import '@fontsource/space-grotesk/700.css';
import './wall.css';
import Wall from './Wall.svelte';

// /wall/<code>[/<page>]
const [, , rawCode = '', page = ''] = location.pathname.split('/');
const code = rawCode.toUpperCase();
const target = document.getElementById('app')!;

mount(Wall, { target, props: { code } });
