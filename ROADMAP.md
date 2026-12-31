# ROADMAP — PartyCockpit

Party show na plátno (Stage, operátorský Cockpit ve Svelte i Reactu, Guest přes QR), Go backend + SQLite, restyle a animace přes Restyler a ComfyUI · poslední commit 2027-01-01.

Rozdíl mezi plánem a skutečným stavem k **1. 1. 2027**, ověřeno proti hlavní větvi repa. Co z repa ověřit nejde, je označené „neověřeno“.

## Stav

- Stav: rozestavěné
- Zeď deklarací (D23, `Prompts/04-WALL.md`): W0–W5 hotové a nasazené, viz `STATUS.md`

## Zbývá

- [ ] Zeď: ostrý test z telefonu a v Safari, zálohy dat, filtr podle místa a akce (čeká na údaje u kartiček)
- [ ] Ostrý test: vyplnit `.env` (Restyler, CF Access token) a vyzkoušet s živým Restylerem a DJfy (`STATUS.md` „Další kroky“ 1)
- [ ] Rozhodnout, kde poběží party box (JODA v Compose, nebo Raspberry Pi 5), projít runbook `deploy/box/README.md` na skutečném Pi (`STATUS.md` 2, 5)
- [ ] M3: dokončit MirrorBooth stream podle `docs/mirrorbooth-stream.md`, test na LAN s telefony (`STATUS.md` 3)
- [ ] M4: ověřit `ANIMATE_PROVIDER=comfy` celou cestou v okně na L40S; prověřit licenci vah LivePortrait pro B2B (`STATUS.md` 4)
- [ ] M7: ověřit naostro Translator s ASR (okno na SPARKu přes broker) a reálné StyleMap balíčky; restyle_flux na skutečném ComfyUI (`STATUS.md` 6, D22)
- [ ] M5: 3D tanečníci (`STATUS.md` 6)
- [ ] Neověřeno v prohlížeči: stream a mikrofon v Reactu (potřebují https a kameru), CSP v konzoli (`STATUS.md`)

## Údržba

Po milníku odškrtni hotové, doplň nové a oprav datum. Podrobnosti patří do plánů, tady je jen výtah.
