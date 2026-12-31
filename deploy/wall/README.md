# Zeď deklarací: nasazení a provoz

Samostatná veřejná instance PartyCockpitu s `PC_WALL_ONLY=1` (D23). Umí jen stránky zdi:

| Stránka | Adresa | Kdo |
|---|---|---|
| zeď | `https://<WALL_HOST>/wall/<KÓD>` | každý s odkazem |
| přidání | `https://<WALL_HOST>/wall/<KÓD>/add` | telefon (QR na zdi) |
| schvalování | `https://<WALL_HOST>/wall/<KÓD>/review#token=<cockpitToken>` | správce |

## 1. Nastavení

Soubor s nastavením patří mimo repo (`chmod 600`):

```sh
PC_ADMIN_TOKEN=<openssl rand -hex 24>
PC_PUBLIC_URL=https://<WALL_HOST>
PC_WALL_FOOTER="Prototype for discussion. Sample cards written by our team."
WALL_DATA=/<cesta>/wall-data
WALL_PORT=8099
WALL_SUBNET=<volný privátní rozsah /24>
```

Kontejner musí umět do `WALL_DATA` zapisovat. Buď nastav `WALL_USER=<uid>:<gid>` vlastníka
adresáře (`id -u`, `id -g`), nebo nech výchozí uid 65532 a adresář mu předej
(`sudo chown 65532:65532 <WALL_DATA>`):

```sh
mkdir -p <WALL_DATA>
docker compose --env-file <WALL_ENV> -f deploy/wall/docker-compose.yml up -d --build
curl -s http://127.0.0.1:8099/healthz     # ok
```

### Bez buildu na serveru

Slabší server obraz stavět nemusí. Doma `make web` a pak binárka pro Linux:

```sh
cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags="-s -w" -o ../dist/wall/partycockpit ./cmd/partycockpit
```

Na server do jednoho adresáře zkopíruj binárku, `deploy/wall/Dockerfile`
a `deploy/wall/docker-compose.yml`. Do nastavení (tady `.env` vedle nich) přidej
`WALL_CONTEXT=.` a `WALL_DOCKERFILE=Dockerfile`, pak `docker compose up -d --build`.

## 2. https přes Cloudflare Tunnel

`cloudflared` na stejném stroji, cíl `http://127.0.0.1:8099`; HTTP i WebSocket projdou.
Běží-li `cloudflared` v kontejneru, připoj ho do sítě `wall_default` a cíl je `http://wall:8098`.
Nebo `cloudflared` přímo z tohoto Compose: do `./cloudflared/` (jinam přes `WALL_TUNNEL`) dej
`config.yml` a přihlašovací soubor tunelu a spouštěj s `--profile tunnel`.
Port nevystavuj do sítě: instance věří hlavičkám proxy (`PC_TRUST_PROXY=1`), podle kterých
počítá limity na IP.

## 3. Založení zdi

```sh
curl -s https://<WALL_HOST>/api/parties \
  -H 'X-Admin-Token: <PC_ADMIN_TOKEN>' -H 'Content-Type: application/json' \
  -d '{"name":"<NÁZEV>","kind":"wall","themes":["Kindness","Courage","Family","Belonging"]}'
```

Z odpovědi vzniknou dva odkazy: `party.code` do adresy zdi, `cockpitToken` do odkazu na
schvalování. Odkaz na schvalování je klíč; posílej ho jen správci. Ztracený token ukáže
`curl -H 'X-Admin-Token: …' https://<WALL_HOST>/api/parties`.

Nejvýš 8 témat, každé do 24 znaků.

## 4. Provoz

Název a témata (kartičky s odebraným tématem zůstanou na zdi bez tématu):

```sh
curl -X PATCH https://<WALL_HOST>/api/parties/<KÓD> \
  -H 'Authorization: Bearer <cockpitToken>' -H 'Content-Type: application/json' \
  -d '{"themes":["Kindness","Hope"]}'
```

Výměna tokenu, když odkaz na schvalování unikl (starý hned přestane platit, odpověď nese nový):

```sh
curl -X POST https://<WALL_HOST>/api/parties/<KÓD>/cockpit/rotate -H 'Authorization: Bearer <cockpitToken>'
```

Záloha (databáze i fotky jsou v `WALL_DATA`; patří-li uid 65532, příkazy s ní chtějí `sudo`):

```sh
docker compose --env-file <WALL_ENV> -f deploy/wall/docker-compose.yml stop
tar -czf wall-backup.tar.gz -C <WALL_DATA> .
docker compose --env-file <WALL_ENV> -f deploy/wall/docker-compose.yml start
```

Smazání zdi, nevratně, i s fotkami. Zeď se označí jako dávno skončená a úklid ji smaže hned po startu:

```sh
docker compose --env-file <WALL_ENV> -f deploy/wall/docker-compose.yml stop
sqlite3 <WALL_DATA>/partycockpit.db "UPDATE parties SET ends_at = 1 WHERE code = '<KÓD>'"
docker compose --env-file <WALL_ENV> -f deploy/wall/docker-compose.yml start
```

## Co vědět

- Neschválené kartičky se mažou 7 dní po **přidání**. Kartička přidaná dřív a odebraná ze zdi
  proto zmizí při nejbližším úklidu (do 6 hodin) a „Restore“ už ji nevrátí.
- Na jednu IP je nejvýš 8 živých spojení se zdí. Další návštěvníci ze stejné sítě zeď uvidí,
  ale nové kartičky až po obnovení stránky.
- Jeden telefon přidá nejvýš 5 kartiček, 2 za minutu.
