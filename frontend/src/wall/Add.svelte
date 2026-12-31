<script lang="ts">
  import { onDestroy } from 'svelte';
  import { api, store } from '../lib/api';
  import { ownFileUrl, type Asset, type AssetStatus, type Guest, type Party } from '../lib/types';
  import { NO_WALL, cardAlt, errorText, statusOf } from './shared';

  let { code }: { code: string } = $props();

  const MAX_SIDE = 1536;
  const STATUS: Partial<Record<AssetStatus, string>> = {
    pending: 'Waiting for approval',
    approved: 'On the wall',
    rejected: 'Not approved',
  };
  // svelte-ignore state_referenced_locally
  const base = `/api/parties/${code}`;
  // svelte-ignore state_referenced_locally
  const guestKey = `pc.guest.${code}`;

  let party = $state<Party | null>(null);
  let missing = $state(false);
  let photo = $state<Blob | null>(null);
  let preview = $state('');
  let name = $state('');
  let theme = $state('');
  let text = $state('');
  let consent = $state(false);
  let sending = $state(false);
  let sent = $state(false);
  let error = $state('');
  let guestId = $state(storedGuest());
  let mine = $state<Asset[]>([]);

  function storedGuest(): string {
    try {
      return (JSON.parse(store.get(guestKey) ?? 'null') as Guest | null)?.id ?? '';
    } catch {
      return '';
    }
  }
  function forgetGuest() {
    store.del(guestKey);
    guestId = '';
    mine = [];
  }

  async function load() {
    try {
      const p = await api.get<Party>(base);
      missing = p.kind !== 'wall';
      if (missing) return;
      party = p;
      document.title = p.name;
      await loadMine();
    } catch (e) {
      if (statusOf(e) === 404) missing = true;
      else error = errorText(null);
    }
  }
  async function loadMine() {
    if (!guestId) return;
    try {
      const r = await api.get<{ assets: Asset[] }>(`${base}/guests/${guestId}/assets`);
      mine = r.assets.filter((a) => a.kind === 'card');
    } catch (e) {
      if (statusOf(e) === 404) forgetGuest();
    }
  }
  void load();

  // a decision may come while the page is open
  const timer = setInterval(() => {
    if (!document.hidden && mine.some((c) => c.status === 'pending')) void loadMine();
  }, 15_000);
  const onVisible = () => !document.hidden && void loadMine();
  document.addEventListener('visibilitychange', onVisible);
  onDestroy(() => {
    clearInterval(timer);
    document.removeEventListener('visibilitychange', onVisible);
    clearPhoto();
  });

  function clearPhoto() {
    if (preview) URL.revokeObjectURL(preview);
    preview = '';
    photo = null;
  }

  // Scaled to JPEG here, nothing else: the browser applies the EXIF rotation when drawing.
  async function pick(e: Event) {
    const input = e.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;
    error = '';
    try {
      const bmp = await createImageBitmap(file);
      const s = Math.min(1, MAX_SIDE / Math.max(bmp.width, bmp.height));
      const c = document.createElement('canvas');
      c.width = Math.round(bmp.width * s);
      c.height = Math.round(bmp.height * s);
      c.getContext('2d')!.drawImage(bmp, 0, 0, c.width, c.height);
      bmp.close();
      const blob = await new Promise<Blob | null>((r) => c.toBlob(r, 'image/jpeg', 0.9));
      if (!blob) throw new Error('no blob');
      clearPhoto();
      photo = blob;
      preview = URL.createObjectURL(blob);
    } catch {
      error = "That photo couldn't be read. Please try another one.";
    } finally {
      input.value = ''; // the same file can be picked again
    }
  }

  async function join(): Promise<string> {
    const g = await api.post<Guest>(`${base}/guests`, { nickname: name.trim() });
    store.set(guestKey, JSON.stringify(g));
    return (guestId = g.id);
  }

  async function send(e: Event) {
    e.preventDefault();
    if (!photo || !consent || sending) return;
    sending = true;
    error = '';
    const form = new FormData();
    form.append('photo', photo, 'card.jpg');
    form.append('consent', '1');
    form.append('nickname', name.trim());
    form.append('theme', theme);
    form.append('text', text.trim());
    const post = async () => api.post(`${base}/guests/${guestId || (await join())}/cards`, form);
    try {
      const known = !!guestId;
      try {
        await post();
      } catch (err) {
        if (!known || statusOf(err) !== 404) throw err;
        forgetGuest(); // this phone remembers a guest the wall no longer has
        await post();
      }
      sent = true;
      clearPhoto();
      window.scrollTo(0, 0);
      await loadMine();
    } catch (err) {
      error = errorText(err);
    } finally {
      sending = false;
    }
  }

  function another() {
    sent = false;
    theme = text = error = '';
    consent = false;
  }
</script>

<main class="page narrow">
  {#if missing}
    <h1>{NO_WALL}</h1>
  {:else if sent}
    <div class="stack" role="status">
      <h1>Thank you.</h1>
      <p>Your declaration will appear on the wall once it has been approved.</p>
    </div>
    <div class="row">
      <a class="btn" href="/wall/{code}">Back to the wall</a>
      <button class="btn plain" onclick={another}>Add another</button>
    </div>
  {:else if party}
    <div class="stack">
      <a href="/wall/{code}">{party.name}</a>
      <h1>Add your declaration</h1>
      <p>Write it by hand on a card or a piece of paper. Then take a photo of it.</p>
      <p class="hint">Good light, the whole card in the picture.</p>
    </div>

    <form class="stack wide" onsubmit={send}>
      {#if preview}
        <img class="preview" src={preview} alt="Your declaration" />
        <button type="button" class="btn plain" onclick={clearPhoto} disabled={sending}>Retake</button>
      {:else}
        <label class="btn file">Take a photo<input type="file" accept="image/*" capture="environment" onchange={pick} /></label>
        <label class="btn plain file">Choose a photo<input type="file" accept="image/*" onchange={pick} /></label>
      {/if}

      <label class="field">
        First name (optional)
        <input type="text" bind:value={name} maxlength="40" autocomplete="given-name" />
      </label>

      {#if party.themes.length}
        <div class="field" role="group" aria-labelledby="about">
          <span id="about">What is it about? (optional)</span>
          <div class="chips">
            {#each party.themes as t (t)}
              <button type="button" class="chip" aria-pressed={theme === t} onclick={() => (theme = theme === t ? '' : t)}>{t}</button>
            {/each}
          </div>
        </div>
      {/if}

      <label class="field">
        Type what you wrote (optional)
        <textarea bind:value={text} maxlength="400" rows="3" aria-describedby="why"></textarea>
        <span class="hint" id="why">This helps people who use screen readers.</span>
      </label>

      <label class="check">
        <input type="checkbox" bind:checked={consent} />
        <span>I agree that this photo can be shown on this wall and at events.</span>
      </label>

      {#if error}<p class="error" role="alert">{error}</p>{/if}
      <button class="btn" disabled={!photo || !consent || sending}>{sending ? 'Sending…' : 'Send'}</button>
    </form>
  {:else if error}
    <p class="error" role="alert">{error}</p>
  {/if}

  {#if mine.length && !missing}
    <section class="stack wide">
      <h2>Your declarations</h2>
      {#each mine as c (c.id)}
        <div class="own">
          <img src={ownFileUrl(code, guestId, c.file)} alt={cardAlt(c)} />
          <span>{STATUS[c.status] ?? ''}</span>
        </div>
      {/each}
    </section>
  {/if}
</main>
