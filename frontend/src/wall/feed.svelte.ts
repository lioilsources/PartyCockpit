import { api, store } from '../lib/api';
import { connect, type Socket } from '../lib/ws';
import type { Asset, Party } from '../lib/types';
import { statusOf } from './shared';

const FRESH_MS = 10_000;

/** The approved cards of a wall, live. Survives a lost connection on the last known list. */
export class WallFeed {
  party = $state<Party | null>(null);
  /** Most recently approved first. */
  cards = $state<Asset[]>([]);
  /** The first list from the server has arrived. */
  loaded = $state(false);
  offline = $state(false);
  missing = $state(false);
  /** Ids that appeared in the last ten seconds. */
  fresh = $state<string[]>([]);

  private sock: Socket | null = null;
  private closed = false;
  private readonly key: string;

  constructor(private readonly code: string) {
    this.key = `pc.wall.${code}`;
    try {
      const last = JSON.parse(store.get(this.key) ?? 'null') as { party: Party; cards: Asset[] } | null;
      if (last) {
        this.party = last.party;
        this.cards = last.cards;
      }
    } catch {
      /* a broken cache is no cache */
    }
    void this.start();
  }

  close() {
    this.closed = true;
    this.sock?.close();
  }

  private async start() {
    try {
      const p = await api.get<Party>(`/api/parties/${this.code}`);
      if (p.kind !== 'wall') return this.gone();
      this.party = p;
    } catch (e) {
      if (statusOf(e) === 404) return this.gone();
      this.offline = true;
    }
    if (this.closed) return;
    this.sock = connect(
      this.code,
      'viewer',
      (m) => {
        if (m.type === 'party') {
          this.party = m.data;
          this.save();
        } else if (m.type === 'queue') this.setCards(m.data ?? []);
      },
      (online) => (this.offline = !online),
    );
    // sockets are capped per address: a room full of people behind one still sees the wall
    try {
      const q = await api.get<Asset[]>(`/api/parties/${this.code}/queue`);
      if (!this.loaded) this.setCards(q);
    } catch {
      /* the socket keeps trying */
    }
  }

  private gone() {
    this.missing = true;
    store.del(this.key);
  }

  private setCards(queue: Asset[]) {
    const next = queue.filter((a) => a.kind === 'card').reverse();
    if (this.loaded) {
      const known = new Set(this.cards.map((c) => c.id));
      const added = next.filter((c) => !known.has(c.id)).map((c) => c.id);
      if (added.length) {
        this.fresh = [...this.fresh, ...added];
        setTimeout(() => (this.fresh = this.fresh.filter((id) => !added.includes(id))), FRESH_MS);
      }
    }
    this.cards = next;
    this.loaded = true;
    this.save();
  }

  private save() {
    if (this.party) store.set(this.key, JSON.stringify({ party: this.party, cards: this.cards }));
  }
}
