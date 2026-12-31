<script lang="ts">
  import { onDestroy } from 'svelte';
  import QRCode from 'qrcode';
  import { fileUrl } from '../lib/types';
  import Share from './Share.svelte';
  import { WallFeed } from './feed.svelte';
  import { NO_WALL, cardAlt, smallUrl, themeOf, tilt } from './shared';

  let { code }: { code: string } = $props();

  // svelte-ignore state_referenced_locally
  const feed = new WallFeed(code);
  onDestroy(() => feed.close());

  let theme = $state('');
  // a shared card arrives as /wall/<code>#<card id>
  let openId = $state(location.hash.slice(1));
  let dialog = $state<HTMLDialogElement>();
  let qr = $state('');

  // svelte-ignore state_referenced_locally
  const wallUrl = `${location.origin}/wall/${code}`;

  const used = $derived((feed.party?.themes ?? []).filter((t) => feed.cards.some((c) => c.meta.theme === t)));
  const active = $derived(used.includes(theme) ? theme : '');
  const shown = $derived(active ? feed.cards.filter((c) => c.meta.theme === active) : feed.cards);
  const index = $derived(shown.findIndex((c) => c.id === openId));
  const current = $derived(shown[index]);

  $effect(() => {
    if (feed.party) document.title = feed.party.name;
  });
  $effect(() => {
    const url = feed.party?.joinUrl;
    if (url) QRCode.toDataURL(url, { margin: 1, width: 240, color: { dark: '#1f1d1a', light: '#ffffff' } }).then((d) => (qr = d));
  });
  // the open card may leave the wall while someone looks at it
  $effect(() => {
    if (current && !dialog?.open) dialog?.showModal();
    else if (!current && dialog?.open) dialog.close();
  });

  function step(by: number) {
    const next = shown[index + by];
    if (next) openId = next.id;
  }
  function closed() {
    openId = '';
    // or a reload would open the shared card again
    if (location.hash) history.replaceState(null, '', location.pathname);
  }
  function onkeydown(e: KeyboardEvent) {
    if (e.key === 'ArrowLeft') step(-1);
    else if (e.key === 'ArrowRight') step(1);
  }
</script>

{#if feed.missing}
  <main class="page narrow"><h1>{NO_WALL}</h1></main>
{:else if feed.party}
  <main class="page">
    <header class="top">
      <div>
        <h1>{feed.party.name}</h1>
        <p>Handwritten declarations, shown exactly as they were written.</p>
        <p class="muted">
          {feed.cards.length === 1 ? '1 declaration' : `${feed.cards.length} declarations`}
          {#if feed.offline}<span class="offline" role="status">Reconnecting…</span>{/if}
        </p>
        <div class="row actions">
          <a class="btn" href="/wall/{code}/add">Add your declaration</a>
          <Share url={wallUrl} title={feed.party.name} label="Share this wall" />
        </div>
      </div>
      {#if qr}
        <figure class="qr">
          <img src={qr} alt="QR code to add your declaration" width="120" height="120" />
          <figcaption>Scan to add yours from your phone</figcaption>
        </figure>
      {/if}
    </header>

    {#if used.length}
      <div class="chips" role="group" aria-label="Themes">
        <button class="chip" aria-pressed={!active} onclick={() => (theme = '')}>All</button>
        {#each used as t (t)}
          <button class="chip" aria-pressed={active === t} onclick={() => (theme = t)}>{t}</button>
        {/each}
      </div>
    {/if}

    {#if shown.length}
      <div class="grid">
        {#each shown as c (c.id)}
          <button class="card" class:fresh={feed.fresh.includes(c.id)} style:--tilt={tilt(c.id)} onclick={() => (openId = c.id)}>
            <img src={smallUrl(code, c.file)} alt={cardAlt(c)} width={c.meta.w} height={c.meta.h} loading="lazy" />
            {#if c.meta.nickname}<span>{c.meta.nickname}</span>{/if}
          </button>
        {/each}
      </div>
    {:else if feed.loaded}
      <p class="empty">No declarations here yet.</p>
    {/if}

    {#if feed.party.footer}<footer>{feed.party.footer}</footer>{/if}
  </main>
{:else if feed.offline}
  <main class="page narrow"><p role="status">Reconnecting…</p></main>
{/if}

<!-- a click on the dialog element itself is a click on the backdrop -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<dialog
  bind:this={dialog}
  aria-label="Declaration"
  onclose={closed}
  onclick={(e) => e.target === dialog && dialog?.close()}
  {onkeydown}
>
  {#if current}
    <div class="detail">
      <img src={fileUrl(code, current.file)} alt={cardAlt(current)} />
      <div class="about">
        {#if current.meta.nickname}<strong>{current.meta.nickname}</strong>{/if}
        {#if themeOf(current, feed.party)}<span class="tag">{themeOf(current, feed.party)}</span>{/if}
        {#if current.meta.text}<p>{current.meta.text}</p>{/if}
      </div>
      <div class="row">
        <button class="btn plain" onclick={() => dialog?.close()}>Close</button>
        <button class="btn plain" disabled={index <= 0} onclick={() => step(-1)}>Previous</button>
        <button class="btn plain" disabled={index >= shown.length - 1} onclick={() => step(1)}>Next</button>
        <Share url={`${wallUrl}#${current.id}`} title={feed.party?.name ?? ''} />
      </div>
    </div>
  {/if}
</dialog>
