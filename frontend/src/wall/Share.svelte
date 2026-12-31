<script lang="ts">
  // The phone's own share sheet; where there is none, the link goes to the clipboard.
  let { url, title, label = 'Share', plain = true }: { url: string; title: string; label?: string; plain?: boolean } = $props();

  let note = $state('');
  let timer: ReturnType<typeof setTimeout> | undefined;
  $effect(() => () => clearTimeout(timer));

  async function share() {
    if (navigator.share) {
      try {
        await navigator.share({ title, url });
        return;
      } catch (e) {
        // closing the sheet is not an error; anything else falls back to copying
        if (e instanceof DOMException && e.name === 'AbortError') return;
      }
    }
    try {
      await navigator.clipboard.writeText(url);
      note = 'Link copied';
    } catch {
      note = "The link couldn't be copied.";
    }
    clearTimeout(timer);
    timer = setTimeout(() => (note = ''), 3000);
  }
</script>

<button class="btn" class:plain onclick={share}>{label}</button>
<span class="hint" role="status">{note}</span>
