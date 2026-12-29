# Zadání: Zeď deklarací (`wall`): ručně psané kartičky, schvalování, živá zeď

Jsi Claude session v repu PartyCockpit (veřejné repo
https://github.com/lioilsources/PartyCockpit). Přidej do stejné binárky druhý
druh party: **zeď** (`kind = wall`). Člověk napíše deklaraci rukou na kartičku,
vyfotí ji telefonem, správce ji schválí a kartička se objeví na zdi. Zeď se
prochází v prohlížeči podle témat a později promítá na plátno. Zadání je
samostatné: všechno, co potřebuješ, je tady, v `CLAUDE.md`, `DECISIONS.md`
a v kódu. Rozhodnutí zapiš jako **D23** do `DECISIONS.md` (šablona dole).

## Proč

První pilot mimo party: nezisková organizace sbírá na živých akcích ručně
psané deklarace (stovky kartiček) a chce je mít jako „živou zeď do kapsy“,
na kterou lidé přidávají vlastní. PartyCockpit už umí to těžké: telefon →
schválení → plátno, soubory podle stavu, limity, jedna přenosná binárka.
Zeď je stejná cesta bez GPU a bez party.

Repo je veřejné: **žádné jméno organizace ani lidí v kódu, commitech, testech
a dokumentaci.** Název zdi a patička jsou data a env, ne zdroják.

**Termín:** W0–W4 hotové a nasazené do pondělí 4. 1. 2027. W5 až potom.

## Co ukázka musí umět (slíbeno, nic víc)

1. **Procházet zeď podle témat** na notebooku i telefonu.
2. **Přidat deklaraci z telefonu** jako fotku ručně psané kartičky.
3. **Soukromé schvalování:** správce vidí každou novou kartičku a rozhodne,
   než se objeví na zdi.

## Co ukázka nesmí

- Kartičku nic neupravuje: žádný restyle, filtr, AI, ořez, tónování. Jen
  zmenšení a JPEG. Rukopis zůstává přesně tak, jak ho člověk vyfotil.
- Na stránkách zdi není rukopisný font (Caveat) ani glyfy z D16. Jediný
  rukopis jsou fotky.
- Nic z party není vidět ani dosažitelné: hudba, tanec, reakce, slideshow,
  webtoon, losování, hra, titulky, streamy, vzkazy fontem.
- Žádný český text. Stránky zdi jsou anglicky a nikdy neukazují text chyby
  ze serveru (ty jsou česky).
- Prohlížeč příjemce nedostane nic z party: titulek „PartyCockpit“, ikonu,
  manifest „Party“, `lang="cs"` ani kód party komponent. Stránky zdi mají
  vlastní vstup `wall.html` a vlastní bundle.
- Plátno party (`/stage`) se ke zdi nepřipojí. Zeď nemá scény ani PANIC,
  takže se na ní nikdy neobjeví `slideshow` z FineTuneGallery.

## Než začneš

1. Přečti `CLAUDE.md` (invarianty, build, mapa), v `DECISIONS.md` D5, D17,
   D19, D21 a D22, a tyhle soubory: `backend/internal/api/server.go` (routy,
   middleware `party`/`guest`/`guestWrite`/`cockpit`, `ws`, `spa`, `janitor`),
   `api/handlers.go` (`createParty`, `createGuest`, `createSticker`,
   `moderate`, `pushQueue`, `cockpitPayload`),
   `api/access.go` (`serveFile`, `fileKey`, tickety), `store/schema.go`,
   `store/store.go` (`CreateParty`, `SetAssetStatus`, `StageQueue`,
   `FilePublic`), `frontend/src/guest/Photo.svelte` (zmenšení fotky v
   prohlížeči), `frontend/src/lib/{api,ws,types}.ts`, `frontend/index.html`,
   `frontend/src/main.ts`, `frontend/vite.config.ts`.
2. `make check` musí projít na začátku i po každém commitu.
3. Go testy pouštěj s `-timeout 120s`. První překlad `modernc.org/sqlite`
   trvá minuty; když Bash vyprší, pusť znovu.
4. Testovací server: `PC_ADDR=127.0.0.1:18098`, data do dočasného adresáře,
   mock providery. Proces zabíjej `pkill -x partycockpit`.
5. Git: hook blokuje `git add -A`; přidávej soubory jmenovitě. Commituj po
   každém milníku, **nepushuj** bez pokynu uživatele. Do repa nikdy LAN IP,
   tokeny, hostname ani domácí cesty.
6. Ověření v Chrome přes `mcp__claude-in-chrome__*`, telefon jako viewport
   390×844. Screenshoty pro uživatele posílej `SendUserFile`.

## Rozhodnutí, která jsou daná

| Věc | Rozhodnutí | Proč |
|---|---|---|
| Kde to žije | Stejná binárka, stejná DB, nový `parties.kind` (`party` výchozí, `wall`) | Jedna cesta telefon → schválení → plátno; později stejný balíček jako box na akci (D20, D22) |
| Co dostane pilot | **Odkaz na hostovanou instanci**, ne spustitelný soubor | `make dist` nemá macOS, nepodepsaná binárka spustí varování systému, a telefon by potřeboval LAN adresu a firewall. Binárka je forma pro akci bez internetu, ne pro první ukázku |
| Kód zdi | 12 znaků z `partyAlphabet` (party má 5) | Kód je jediná ochrana čtení a zeď je na internetu; nikdo ho neopisuje, jde přes odkaz a QR |
| Konec | Zeď nekončí: `ends_at = created_at + 10 let`; janitor beze změny | `partyOpen` a janitor zůstanou jednoduché |
| Moderace | Vždy `strict`. `relaxed`, `autoLive`, `djfyCode`, `endsAt` v PATCH pro zeď → 400. Klasifikátor se nevolá | Nenávistný text na kartičce pozná jen člověk |
| Kartička | Nový `assets.kind = card`, rovnou `pending`. Žádný `upload`/`source`, žádný job | Fotka kartičky **je** výsledek; invariant „originál nikdy na plátno“ platí dál pro `upload` |
| Kdo dává téma | Autor si může jedno vybrat, správce ho může změnit. Témata jsou seznam u zdi | Bez AI klasifikace; téma je rozhodnutí lidí |
| Živá zeď | Nová role socketu `viewer` (jen čte, jen pro zeď) | Kartička se po schválení objeví bez obnovení stránky; `/queue` je s kódem veřejná už teď |
| Vstup frontendu | Druhý HTML vstup `frontend/wall.html` + `src/wall/main.ts` (Vite multi-page). Importuje jen `src/wall/*` a `src/lib/{api,ws,types}.ts` | `index.html` má titulek „PartyCockpit“, `lang="cs"`, manifest „Party“ a ikonu party; jeden bundle by navíc poslal do prohlížeče všechny party komponenty |
| Plátno | Zeď nemá scény. Velká obrazovka je stránka `/wall/<KÓD>/screen` se socketem `viewer` (W5) | Čte jen schválené; `stage_key`, `Stage.svelte` a `scene_state` zůstávají jen party |
| Oddělení | Kód zdi v samostatných souborech (`api/wall.go`, `src/wall/*`); do sdílených souborů jen krátké větve | Zeď půjde později vyříznout do vlastního repa |
| UI správce | Vlastní stránka „Review“, ne Cockpit | Cockpit je česky a má 12 sekcí party |
| Jazyk | Stránky zdi anglicky, texty natvrdo v komponentách (seznam dole). Žádná i18n knihovna | Tři stránky |
| Vzhled | Světlý „papír“, vlastní `wall.css` s vlastními tokeny, font Space Grotesk | `app.css` je tmavý neon party a do vstupu zdi se neimportuje |
| Instance | Samostatná, `PC_WALL_ONLY=1` | Veřejný internet: party UI a katalogy nesmí být dosažitelné |

## W0: backend

### Schéma (migrace 5, přidej na konec `migrations`)

```sql
ALTER TABLE parties ADD COLUMN kind TEXT NOT NULL DEFAULT 'party';  -- party | wall
ALTER TABLE parties ADD COLUMN themes TEXT NOT NULL DEFAULT '[]';   -- wall: JSON pole názvů témat
```

`store.Party`: `Kind string` (`json:"kind"`), `Themes []string`
(`json:"themes"`, v JSON vždy `[]`, nikdy `null`, viz D21). Uprav `partyCols`,
`scanParty`, INSERT. `PartyPatch` dostane `Themes *[]string`.

### Založení

`POST /api/parties` (admin) bere navíc `kind` a `themes`:

```json
{"name": "…", "kind": "wall", "themes": ["Kindness", "Courage", "Family", "Belonging"]}
```

- `kind` chybí nebo `party` → dnešní chování beze změny.
- `kind = wall`: kód 12 znaků, `mode = strict`, `ends_at = now + 10 let`.
  Témata: každé `clean(t, 24)`, neprázdné, bez duplicit (bez ohledu na
  velikost písmen), nejvýš 8; jinak 400. Řádek `scene_state` vznikne jako
  u party, zeď ho nepoužívá.
- Odpověď má stejný tvar: `{party, cockpitToken, stageKey}`.
- `joinURL` pro zeď vrací `<base>/wall/<KÓD>/add`.
- `openParty` (box, D20) zdi ignoruje.

### Kartička

`POST /api/parties/{code}/guests/{gid}/cards`: `guestWrite` a navíc
`allowIP(w, r, 5)`. Multipart do 8 MB:

| Pole | Pravidlo |
|---|---|
| `photo` | povinné; `providers.Normalise` (≤ 1536 px, JPEG 90, zahodí EXIF) |
| `consent` | musí být `"1"`, jinak 400 |
| `nickname` | křestní jméno, `clean(…, 40)`, smí být prázdné |
| `theme` | přesně jedno z témat zdi, jinak se uloží prázdné |
| `text` | přepis od autora, `clean(…, 400)`, smí být prázdný |

- Limity: 5 kartiček na hosta (409), 2 za minutu (429), přes `GuestPosts`
  s `kind = "card"`.
- Uloží `<id>.jpg` do `partyDir` a asset `{Kind: "card", File, Status:
  "pending", NSFWScore: -1, Meta: {nickname, theme, text, w, h}}`. Pak
  `pushCockpit`, odpověď 201 s assetem.
- Nevolá `finishAsset` ani klasifikátor.

`createGuest` pro zeď: prázdná přezdívka → `"Ally"`, kontrola `NicknameTaken`
se přeskočí (dvě Mary jsou v pořádku), limit 5000 hostů místo 400.

### Schválení, téma, odebrání

- Schválení a zamítnutí beze změny: `POST …/assets/{id}/approve|reject`.
  `SetAssetStatus` kartičku po schválení zařadí do `stage_queue`, `FilePublic`
  ji pak vydá přes `/files`. Odebrání ze zdi je dnešní `DELETE …/queue/{id}`.
- Nové `PUT /api/parties/{code}/assets/{id}/theme` (cockpit), tělo
  `{"theme": "Courage"}` nebo `""`. Jen `kind = card` (jinak 404), téma musí
  být v seznamu zdi (jinak 400). Změní `meta.theme`, pak `pushQueue`
  a `pushCockpit`, odpověď 204.
- `PATCH /api/parties/{code}` pro zeď přijme jen `name` a `themes`.
- Janitor: zamítnuté kartičky starší 7 dní (`created_at`) smaž i se souborem.

### Co zeď smí volat

V `s.party()` zkontroluj `r.Pattern` (Go 1.26 ho má). Pro `kind = wall`
projde jen tenhle seznam, všechno ostatní vrací 404:

```
GET    /api/parties/{code}
POST   /api/parties/{code}/guests
GET    /api/parties/{code}/guests/{gid}/assets
GET    /api/parties/{code}/guests/{gid}/files/{name}
POST   /api/parties/{code}/guests/{gid}/cards
GET    /api/parties/{code}/queue
GET    /api/parties/{code}/cockpit
POST   /api/parties/{code}/cockpit/ticket
POST   /api/parties/{code}/cockpit/rotate
PATCH  /api/parties/{code}
POST   /api/parties/{code}/assets/{id}/approve
POST   /api/parties/{code}/assets/{id}/reject
PUT    /api/parties/{code}/assets/{id}/theme
DELETE /api/parties/{code}/queue/{id}
```

Obráceně: `…/cards` a `…/theme` vrací pro `kind = party` 404.

- `…/scene` a `…/panic` v seznamu nejsou: zeď scény nemá.
- `cockpitPayload` pro zeď: `assets` všechny, `guests`, `ideas`, `jobs`
  prázdné `[]`, `config` jen `{fileKey}` (žádné `stageKey`, `djfyUrl`,
  `restyle`, `animate`).

### Socket `viewer`

- `hub.Viewer Role = "viewer"`, v `frontend/src/lib/ws.ts` přidej do `Role`.
- `ws()`: `viewer` jen pro zeď (pro party 400), bez klíče, nejvýš 8 socketů
  na IP (stejný počet jako u hostů). Role `stage`, `guest` a `streamer`
  pro zeď 400.
- `helloFor`: `viewer` dostane `party` a `queue`.
- `pushQueue` posílá i na `hub.Viewer`. Ostatní `Hub.Broadcast` se seznamem
  rolí nech být; bez seznamu jsou jen `party`, `panic`, `music`, `tempo`
  a ty jsou neškodné.

### Režim `PC_WALL_ONLY=1`

`config`: `WallOnly bool`, `WallFooter string` (`PC_WALL_FOOTER`, prostý text
do 160 znaků; jde do `GET /api/parties/{code}` jako `footer`, jen pro zeď).

- Start s `PC_WALL_ONLY=1` bez `PC_ADMIN_TOKEN` skončí chybou.
- `POST /api/parties` přijme jen `kind = wall`, jinak 400.
- 404 vrací: `/metrics`, `/api/motions`, `/api/styles`, `/api/gallery…`,
  `/stylemaps/…`, `/api/glyphs`, `/glyphs/…`, `/api/webtoon`, `/webtoon/…`,
  `/box`, `/api/box`, `/cockpit/{code}`.
- `spa()`: cesty `/wall/…` dostanou `wall.html`, a to v každém režimu.
  S `PC_WALL_ONLY=1` se `index.html` nevydá nikdy: `/`, `/stage/…`,
  `/join/…`, `/recap/…`, `/react/…`, `/manifest.webmanifest`, `/icon.svg`,
  `/icon-512.png` a `/apple-touch-icon.png` vrací 404 s textem `Not found`.
  Soubory v `assets/` a `/wall-icon.svg` beze změny.
  `/robots.txt` → `User-agent: *` + `Disallow: /`.
- Hlavičky navíc: `X-Robots-Tag: noindex, nofollow` a CSP ostře
  (`Content-Security-Policy` místo `-Report-Only`). Ověř v konzoli Chrome, že
  stránky zdi nehlásí porušení.

### Testy (Go, podle vzoru `api/security_test.go`)

- zeď: kód 12 znaků, `ends_at` za roky, témata vyčištěná;
- `/wall/X` vrací HTML bez řetězce `PartyCockpit` a bez odkazu na manifest;
- kartička: bez `consent` 400; téma mimo seznam se uloží prázdné; šestá 409;
- čekající kartička není v `/queue`, `/files` ji bez klíče nevydá, s `fileKey`
  ano, autor ji vidí přes svůj endpoint;
- po schválení je v `/queue`, `/files` ji vydá, socket `viewer` dostane `queue`;
- uložený JPEG neobsahuje `Exif` (nahraj JPEG s APP1 segmentem);
- zeď vrací 404 na `…/stickers`, `…/photos`, `…/music/search`, `…/lottery`,
  `…/recap`; party vrací 404 na `…/cards`;
- `PATCH` s `mode: relaxed` na zdi 400; `…/scene` a `…/panic` na zdi 404;
  socket s rolí `stage` na zdi 400;
- `cockpit` zdi nemá v `config` klíče `djfyUrl` ani `stageKey`;
- `PC_WALL_ONLY`: `/`, `/join/X`, `/stage/X`, `/manifest.webmanifest`,
  `/api/styles`, `/metrics` 404; `kind: party` 400; hlavička `X-Robots-Tag`;
- janitor smaže zamítnutou kartičku starší 7 dní i se souborem.

## Frontend: společné

- Vlastní vstup `frontend/wall.html`. V `vite.config.ts`:
  `build.rollupOptions.input = { main: 'index.html', wall: 'wall.html' }`
  a malý plugin s `configureServer`, který ve vývoji přepíše `/wall/…` na
  `/wall.html` (jinak by Vite vrátil `index.html`). `App.svelte`
  a `index.html` se nemění. Hlavička `wall.html`:

  ```html
  <html lang="en">
  <meta name="theme-color" content="#f4efe6" />
  <link rel="icon" href="/wall-icon.svg" type="image/svg+xml" />
  <title>Wall</title>
  ```

  Bez manifestu a bez `apple-touch-icon`. `frontend/public/wall-icon.svg` je
  neutrální obrys kartičky se třemi linkami, inkoust `#1f1d1a`, žádná značka.
- `src/wall/main.ts` rozhoduje podle cesty: `/wall/<KÓD>` → `Wall.svelte`,
  `/wall/<KÓD>/add` → `Add.svelte`, `/wall/<KÓD>/review` → `Review.svelte`
  (W5: `/wall/<KÓD>/screen` → `Screen.svelte`). Kód převádí na velká písmena.
  Importuje jen `src/wall/*`, `src/lib/{api,ws,types}.ts`, `qrcode`
  a `@fontsource/space-grotesk` (400, 700). Nic ze `stage/`, `guest/`,
  `cockpit/`, žádný Caveat, žádný `app.css`.
- `document.title` nastaví stránka na název zdi (Review: „(N) Review“).
- `lib/types.ts`: `Party.kind`, `Party.themes`, `Party.footer?`,
  `Asset.kind` + `'card'`, `Asset.meta.theme?`. React Cockpit sdílí typy
  přes `@pc`: `make check` musí projít i tam.
- `wall/wall.css` je jediný styl tohoto vstupu, tokeny v `:root`:

  ```css
  --wall-bg: #f4efe6;  --wall-ink: #1f1d1a;  --wall-muted: #6b665e;
  --wall-line: #ddd5c7; --wall-card: #ffffff; --wall-accent: #b3541e;
  ```

- Tlačítka: inkoust na papíře, výška aspoň 44 px, viditelný focus. Respektuj
  `prefers-reduced-motion`.
- Chyby: text ze serveru se nezobrazuje. Podle stavu: 400 „That photo
  couldn't be read. Please try another one.“, 409 „You've already added the
  maximum number of declarations.“, 410 „This wall is closed.“, 413 „That
  photo is too large.“, 429 „Please wait a moment and try again.“, jinak
  „Something went wrong. Please try again.“

## W1: zeď (`/wall/<KÓD>`), slib 1

- Data: `GET /api/parties/{code}` (když `kind !== 'wall'` nebo 404: „This
  wall doesn't exist.“), pak socket `viewer`; kartičky jsou položky `queue`
  s `kind === 'card'`, nejnovější první. Poslední seznam drž v localStorage
  `pc.wall.<kód>`; bez spojení malé „Reconnecting…“.
- Hlavička: název zdi, pod ním „Handwritten declarations, shown exactly as
  they were written.“ a počet („1 declaration“ / „N declarations“).
- Témata: čipy „All“ a ta témata zdi, která mají aspoň jednu kartičku.
  Kartička s tématem mimo seznam se bere jako bez tématu.
- Mřížka: CSS sloupce (2 telefon, 3 tablet, 4 až 5 desktop). Kartička je
  `<img>` s bílým okrajem, měkkým stínem a natočením do ±2° (deterministicky
  z `id`), pod ní jméno, pokud je. `alt` je `meta.text`, jinak „Handwritten
  declaration“ a případně „ by {nickname}“. `loading="lazy"`.
- Nová kartička se objeví nahoře s krátkým prolnutím.
- Klepnutí: `<dialog>` s velkou fotkou, jménem, tématem a přepisem. Esc
  a klepnutí vedle zavírá, šipky listují. Popisky „Close“, „Previous“, „Next“.
- Tlačítko „Add your declaration“ → `/wall/<KÓD>/add`. Od šířky 900 px navíc
  QR na stejnou adresu (`qrcode`, už je v závislostech) s popiskem „Scan to
  add yours from your phone“.
- Prázdný stav: „No declarations here yet.“ Patička: `party.footer`.

## W2: přidání (`/wall/<KÓD>/add`), slib 2

Telefon napřed, jeden sloupec.

1. Nadpis „Add your declaration“, text „Write it by hand on a card or a piece
   of paper. Then take a photo of it.“, drobně „Good light, the whole card in
   the picture.“
2. „Take a photo“ (`<input type="file" accept="image/*"
   capture="environment">`) a „Choose a photo“ (bez `capture`). Zmenšení jako
   v `guest/Photo.svelte`: `createImageBitmap`, nejvýš 1536 px, JPEG 0,9.
   Náhled a „Retake“.
3. Pole: „First name (optional)“; „What is it about? (optional)“ jako čipy
   témat, nejvýš jedno; „Type what you wrote (optional)“ s nápovědou „This
   helps people who use screen readers.“ (400 znaků).
4. Zaškrtávátko, bez něj je „Send“ neaktivní: „I agree that this photo can be
   shown on this wall and at events.“
5. „Send“ („Sending…“): když v localStorage `pc.guest.<kód>` není host,
   nejdřív `POST …/guests` s `nickname` (jméno, nebo prázdné), pak
   `POST …/cards`.
6. Hotovo: „Thank you.“, „Your declaration will appear on the wall once it
   has been approved.“, tlačítka „Back to the wall“ a „Add another“.
7. Dole „Your declarations“ z `GET …/guests/{gid}/assets` (jen `card`),
   náhled přes `ownFileUrl`, stav „Waiting for approval“ / „On the wall“ /
   „Not approved“.

## W3: schvalování (`/wall/<KÓD>/review`), slib 3

- Přihlášení jako Cockpit (D19): `#token=` se přečte jednou, uloží do
  `pc.cockpit.<kód>` a smaže z adresy. `GET …/cockpit` ověří; 401 → „This
  review link is not valid.“ Socket role `cockpit` s ticketem.
- Nahoře název zdi, věta „Nothing appears on the wall until you approve it.“,
  odkaz „Open the wall“, stav spojení. `document.title` = „(N) Review“,
  když něco čeká.
- **Waiting for approval (N):** velká fotka (`fileUrl(code, file, fileKey)`),
  „From {nickname}“ nebo „No name given“, přepis pod „Typed text:“, řádek
  „Theme:“ s čipy (včetně „None“; klepnutí volá `PUT …/theme`), tlačítka
  „Approve“ a „Reject“. Prázdné: „Nothing is waiting.“
- **On the wall (N):** náhledy, čipy tématu, „Remove from wall“.
- **Not approved (N):** sbalené, „Restore“ (= approve).
- Žádné scény, hudba, hosté ani slovo „party“.

## W4: nasazení a runbook

- `deploy/wall/docker-compose.yml`: vlastní služba, vlastní adresář dat,
  `mem_limit: 512m`, env ze souboru mimo repo:
  `PC_WALL_ONLY=1`, `PC_ADMIN_TOKEN`, `PC_PUBLIC_URL=https://<WALL_HOST>`,
  `PC_TRUST_PROXY=1`, `PC_WALL_FOOTER`, `RESTYLE_PROVIDER=mock`,
  `ANIMATE_PROVIDER=mock`, `MODERATION=none`.
- https přes Cloudflare Tunnel jako v D22 (HTTP i WebSocket projdou).
- `deploy/wall/README.md`: založení zdi (`curl` s `X-Admin-Token`, tělo viz
  „Založení“), dva odkazy, které z odpovědi vzniknou
  (`https://<WALL_HOST>/wall/<KÓD>` a `…/wall/<KÓD>/review#token=<cockpitToken>`),
  změna témat přes `PATCH`, výměna tokenu, záloha adresáře dat, smazání zdi.
  V repu jen zástupné `<WALL_HOST>`.
- `.env.example`: `PC_WALL_ONLY`, `PC_WALL_FOOTER` s komentářem.
- `CLAUDE.md`: do mapy `frontend/src/wall`, do invariantů body ze sekce
  „Co ukázka nesmí“.

**Ostrý test dělá uživatel, ne ty:** z telefonu přidá vlastní rukou psané
kartičky přes `/add`, schválí je v `/review` a dvě nechá čekat, aby si
příjemce odkazu schválení hned vyzkoušel.

## W5 (až po W4): velká obrazovka (`/wall/<KÓD>/screen`)

- `wall/Screen.svelte`, socket `viewer`, celá obrazovka, bez kurzoru. Mřížka
  posledních 40 kartiček; každých 8 s se jedna zvětší doprostřed se jménem;
  nová přiletí a 10 s má štítek „New“. Prázdné: „Be the first to add
  a declaration.“
- V rohu QR na `party.joinUrl` s popiskem „Add your declaration“.
- Bez spojení jede dál z posledního seznamu (stejná cache jako zeď).
- V Review odkaz „Show on a big screen“ → `/wall/<KÓD>/screen`.
- `Stage.svelte`, `sceneKinds` ani `SceneKind` se nemění.

## Ověření před předáním

`make check` zelené. V Chrome na mock instanci s `PC_WALL_ONLY=1`:

1. `/wall/<KÓD>` prázdná, pak s kartičkami; filtr témat; dialog; QR na desktopu.
2. `/add` v 390×844: fotka → náhled → odeslání → „Your declarations“.
3. `/review#token=…`: token zmizí z adresy; schválení se do 2 s objeví
   v druhém okně se zdí bez obnovení; změna tématu; odebrání; obnovení.
4. `/`, `/join/<KÓD>`, `/cockpit/<KÓD>`, `/stage/<KÓD>` vrací 404; konzole
   bez hlášek CSP.
5. Záložka prohlížeče: titulek je název zdi, ikona neutrální. Ve zdroji
   stránky ani v načtených skriptech (Network) není „PartyCockpit“ ani český
   text.
6. Nikde český text ani slovo „party“.

Uživateli pošli screenshoty tří stránek (telefon i desktop) a seznam toho,
co zůstalo neověřené.

## Otázky pro Olina

Když neodpoví, rozhodni podle výchozí hodnoty a zapiš do D23.

1. Kde instance poběží a pod jakým hostname? Výchozí: Compose na domácím
   serveru za Cloudflare Tunnel; hostname jen v `.env`.
2. Název zdi a text patičky. Výchozí patička: „Prototype for discussion.
   Sample cards written by our team.“
3. Ukázková témata. Výchozí: Kindness, Courage, Family, Belonging. Jsou to
   příklady; skutečná témata určí majitel zdi.

## Mimo rozsah (nezačínej)

Hromadný import existující sbírky a stránkování stavu (dnes se posílá celý
stav, stačí na stovky kartiček); hledání a přepis; „jedna deklarace denně“;
hlasové deklarace; překlady a dabing; filtr podle místa a akce (chybí data
u kartiček); smazání vlastní kartičky autorem; editor témat v Review;
offline box na akci včetně macOS buildu; účty a víc správců.

## Šablona D23

```
## D23: Zeď deklarací (2027-01-XX)
Zadání: `Prompts/04-WALL.md`.
- Druhý druh party `kind = wall` ve stejné binárce: kartička (`kind = card`)
  je fotka rukopisu, zobrazuje se bez úprav, vždy čeká na správce.
- Zeď nekončí (ends_at +10 let), kód má 12 znaků, čtení jen s kódem,
  schvalování jen s tokenem. Role socketu `viewer` jen čte.
- `PC_WALL_ONLY=1`: veřejná instance bez party UI a katalogů, CSP ostře,
  noindex.
- Stránky zdi mají vlastní vstup `wall.html` a vlastní bundle; zeď nemá
  scény a velká obrazovka je `/wall/<kód>/screen` se socketem `viewer`.
- Stránky zdi anglicky, bez rukopisných fontů; chyby podle stavu, ne textu.
- Kód zdi je v oddělených souborech, aby šel při ostrém provozu vyříznout
  do vlastního repa.
- Odpovědi na otázky 1–3: …
- Neověřeno: …
```
