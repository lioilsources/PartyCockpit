<script lang="ts">
  import { onDestroy } from 'svelte';
  import { api, store } from '../lib/api';
  import { connect, type Socket } from '../lib/ws';
  import { fileUrl, type Asset, type CockpitState, type Party } from '../lib/types';
  import { NO_WALL, cardAlt, statusOf, themeOf } from './shared';

  let { code }: { code: string } = $props();

  // svelte-ignore state_referenced_locally
  const base = `/api/parties/${code}`;
  // svelte-ignore state_referenced_locally
  const tokenKey = `pc.cockpit.${code}`;

  // #token= is read once, stored and dropped from the address (D19)
  const fromUrl = new URLSearchParams(location.hash.slice(1)).get('token');
  if (fromUrl) {
    store.set(tokenKey, fromUrl);
    history.replaceState(null, '', location.pathname);
  }
  const token = fromUrl ?? store.get(tokenKey) ?? '';

  let party = $state<Party | null>(null);
  let st = $state<CockpitState | null>(null);
  let problem = $state('');
  let error = $state('');
  let offline = $state(false);
  let busy = $state<string[]>([]);
  let sock: Socket | null = null;

  const cards = $derived((st?.assets ?? []).filter((a) => a.kind === 'card'));
  // oldest first: a card that arrives now must not push another one under the reviewer's finger
  const waiting = $derived(cards.filter((c) => c.status === 'pending').reverse());
  const onWall = $derived(cards.filter((c) => c.status === 'approved'));
  const refused = $derived(cards.filter((c) => c.status === 'rejected'));
  const src = (c: Asset) => fileUrl(code, c.file, st?.config.fileKey);

  $effect(() => {
    document.title = waiting.length ? `(${waiting.length}) Review` : 'Review';
  });

  function stop(why: string) {
    problem = why;
    sock?.close();
  }
  function badToken() {
    store.del(tokenKey);
    stop('This review link is not valid.');
  }

  async function refresh() {
    st = await api.get<CockpitState>(`${base}/cockpit`, token);
  }

  async function start() {
    if (!token) return badToken();
    try {
      const p = await api.get<Party>(base);
      if (p.kind !== 'wall') return stop(NO_WALL);
      party = p;
      await refresh();
    } catch (e) {
      if (statusOf(e) === 401) return badToken();
      if (statusOf(e) === 404) return stop(NO_WALL);
      offline = true; // the socket keeps trying
    }
    sock = connect(
      code,
      'cockpit',
      (m) => {
        if (m.type === 'party') party = m.data;
        else if (m.type === 'cockpit') st = m.data;
      },
      (online) => (offline = !online),
      async () => {
        try {
          return await api.post<{ ticket: string }>(`${base}/cockpit/ticket`, {}, token);
        } catch (e) {
          if (statusOf(e) === 401) badToken(); // the token was replaced
          throw e;
        }
      },
    );
  }
  void start();
  onDestroy(() => sock?.close());

  async function act(c: Asset, call: () => Promise<unknown>) {
    if (busy.includes(c.id)) return;
    busy = [...busy, c.id];
    error = '';
    try {
      await call();
      await refresh();
    } catch (e) {
      if (statusOf(e) === 401) badToken();
      else error = 'Something went wrong. Please try again.';
    } finally {
      busy = busy.filter((id) => id !== c.id);
    }
  }
  const approve = (c: Asset) => act(c, () => api.post(`${base}/assets/${c.id}/approve`, {}, token));
  const reject = (c: Asset) => act(c, () => api.post(`${base}/assets/${c.id}/reject`, {}, token));
  const remove = (c: Asset) => act(c, () => api.del(`${base}/queue/${c.id}`, token));
  const setTheme = (c: Asset, theme: string) => act(c, () => api.put(`${base}/assets/${c.id}/theme`, { theme }, token));
</script>

{#snippet themes(c: Asset)}
  {#if party?.themes.length}
    <div class="chips" role="group" aria-label="Theme">
      <span>Theme:</span>
      {#each ['', ...party.themes] as t (t)}
        <button class="chip" aria-pressed={themeOf(c, party) === t} disabled={busy.includes(c.id)} onclick={() => setTheme(c, t)}>{t || 'None'}</button>
      {/each}
    </div>
  {/if}
{/snippet}

{#snippet about(c: Asset)}
  <p><strong>{c.meta.nickname ? `From ${c.meta.nickname}` : 'No name given'}</strong></p>
  {#if c.meta.text}<p><span class="muted">Typed text:</span> {c.meta.text}</p>{/if}
{/snippet}

<main class="page review">
  {#if problem}
    <h1>{problem}</h1>
  {:else if party && st}
    <header class="stack">
      <h1>{party.name}</h1>
      <p>Nothing appears on the wall until you approve it.</p>
      <p>
        <a href="/wall/{code}" target="_blank" rel="noopener">Open the wall</a> ·
        <a href="/wall/{code}/screen" target="_blank" rel="noopener">Show on a big screen</a>
        <span class={offline ? 'offline' : 'online'} role="status">{offline ? 'Reconnecting…' : 'Connected'}</span>
      </p>
    </header>
    {#if error}<p class="error" role="alert">{error}</p>{/if}

    <section class="stack wide">
      <h2>Waiting for approval ({waiting.length})</h2>
      {#each waiting as c (c.id)}
        <article class="waiting">
          <img src={src(c)} alt={cardAlt(c)} width={c.meta.w} height={c.meta.h} />
          <div class="stack">
            {@render about(c)}
            {@render themes(c)}
            <div class="row">
              <button class="btn" disabled={busy.includes(c.id)} onclick={() => approve(c)}>Approve</button>
              <button class="btn plain" disabled={busy.includes(c.id)} onclick={() => reject(c)}>Reject</button>
            </div>
          </div>
        </article>
      {:else}
        <p class="muted">Nothing is waiting.</p>
      {/each}
    </section>

    <section class="stack wide">
      <h2>On the wall ({onWall.length})</h2>
      {#each onWall as c (c.id)}
        <article class="small">
          <img src={src(c)} alt={cardAlt(c)} loading="lazy" />
          <div class="stack">
            {@render about(c)}
            {@render themes(c)}
            <button class="btn plain" disabled={busy.includes(c.id)} onclick={() => remove(c)}>Remove from wall</button>
          </div>
        </article>
      {/each}
    </section>

    <details>
      <summary>Not approved ({refused.length})</summary>
      <div class="stack wide">
        {#each refused as c (c.id)}
          <article class="small">
            <img src={src(c)} alt={cardAlt(c)} loading="lazy" />
            <div class="stack">
              {@render about(c)}
              <button class="btn plain" disabled={busy.includes(c.id)} onclick={() => approve(c)}>Restore</button>
            </div>
          </article>
        {/each}
      </div>
    </details>
  {:else if offline}
    <p role="status">Reconnecting…</p>
  {/if}
</main>
