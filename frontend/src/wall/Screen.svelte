<script lang="ts">
  import { onDestroy } from 'svelte';
  import QRCode from 'qrcode';
  import { fileUrl } from '../lib/types';
  import { WallFeed } from './feed.svelte';
  import { NO_WALL, cardAlt, tilt } from './shared';

  // The wall on a projector: the newest cards in a grid, one enlarged at a time.
  let { code }: { code: string } = $props();

  const MAX_CARDS = 40;
  const EVERY_MS = 8000;
  const SHOW_MS = 6000;

  // svelte-ignore state_referenced_locally
  const feed = new WallFeed(code);
  let bigId = $state('');
  let lastId = '';
  let qr = $state('');

  const cards = $derived(feed.cards.slice(0, MAX_CARDS));
  const big = $derived(cards.find((c) => c.id === bigId));
  const cols = $derived(Math.max(1, Math.ceil(Math.sqrt(cards.length * 1.7))));
  const rows = $derived(Math.max(1, Math.ceil(cards.length / cols)));

  $effect(() => {
    if (feed.party) document.title = feed.party.name;
  });
  $effect(() => {
    const url = feed.party?.joinUrl;
    if (url) QRCode.toDataURL(url, { margin: 1, width: 320, color: { dark: '#1f1d1a', light: '#ffffff' } }).then((d) => (qr = d));
  });

  let hide: ReturnType<typeof setTimeout>;
  const timer = setInterval(() => {
    const next = cards[(cards.findIndex((c) => c.id === lastId) + 1) % cards.length];
    if (!next) return;
    bigId = lastId = next.id;
    clearTimeout(hide);
    hide = setTimeout(() => (bigId = ''), SHOW_MS);
  }, EVERY_MS);

  onDestroy(() => {
    clearInterval(timer);
    clearTimeout(hide);
    feed.close();
  });
</script>

<main class="screen">
  {#if feed.missing}
    <p class="invite">{NO_WALL}</p>
  {:else if cards.length}
    <div class="tiles" style:--cols={cols} style:--rows={rows}>
      {#each cards as c (c.id)}
        <figure class="tile" class:fresh={feed.fresh.includes(c.id)} style:--tilt={tilt(c.id)}>
          <img src={fileUrl(code, c.file)} alt={cardAlt(c)} />
          {#if feed.fresh.includes(c.id)}<figcaption>New</figcaption>{/if}
        </figure>
      {/each}
    </div>
  {:else if feed.loaded}
    <p class="invite">Be the first to add a declaration.</p>
  {:else}
    <div></div>
  {/if}

  {#if feed.party && !feed.missing}
    <div class="bar">
      <strong>{feed.party.name}</strong>
      {#if qr}
        <span>Add your declaration</span>
        <img src={qr} alt="QR code to add your declaration" />
      {/if}
    </div>
  {/if}

  {#if big}
    {#key big.id}
      <figure class="big">
        <img src={fileUrl(code, big.file)} alt={cardAlt(big)} />
        {#if big.meta.nickname}<figcaption>{big.meta.nickname}</figcaption>{/if}
      </figure>
    {/key}
  {/if}
</main>
