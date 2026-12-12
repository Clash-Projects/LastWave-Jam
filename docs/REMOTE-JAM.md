# Remote Jam over Tailscale (and the browser PWA)

The public Jam server at `https://jam.clashgram.org` needs no setup. This page is
for people who run their **own** LastWave sync server on a home PC and want
friends on another network to join.

The short answer: **Tailscale is optional, not required.** Use it when your
server is private (home LAN, no port forward). If you use Tailscale Serve, the
browser client also gets the HTTPS origin it needs to install as a PWA.

---

## 1. What you need

| Thing | Why |
| :--- | :--- |
| A PC that stays awake while jamming | Runs `lastwave-jam` and, for browser guests, the host app |
| Tailscale on the PC **and** on each remote device | Creates a private `100.x.y.z` network across networks |
| The LastWave app | The host plays the audio; browser guests only receive the room state/stream |
| A browser | iPhone/iPad, Mac, Linux, Windows, Chromebook, Android |

No port forwarding, no public IP, no router changes.

---

## 2. Install Tailscale

1. Create a free tailnet at <https://tailscale.com>.
2. Install Tailscale on the PC running the Jam server and sign in.
3. Install Tailscale on the phone/tablet/laptop that will join remotely and
   sign in to the **same** tailnet.
4. On the PC, copy its Tailscale address:

   ```bash
   tailscale ip -4
   # 100.101.102.103
   ```

That `100.x` address is reachable from every device in your tailnet, even on
cellular.

---

## 3. Run the Jam server

```bash
cd lastwave-jam
PORT=8080 ./server
# or: go run ./cmd/server
```

Do **not** expose port 8080 to the public internet. Tailscale is the private
path; the server is designed for that.

### HTTPS for the PWA (recommended)

Browsers only allow service workers / “Install app” on HTTPS (or localhost).
Tailscale can terminate TLS for you:

```bash
# Private HTTPS on your tailnet:
tailscale serve --bg 8080
# prints something like https://your-pc.tailnet-name.ts.net

# Optional: a public HTTPS URL (anyone with the link, no Tailscale):
tailscale funnel --bg 8080
```

Restart the server with the public URL so invite previews and links are
correct:

```bash
PUBLIC_BASE_URL=https://your-pc.tailnet-name.ts.net PORT=8080 ./server
```

On iOS, open the HTTPS URL in Safari → **Share → Add to Home Screen**. On
Android/Chrome, use the **Install** button in the page header. The installed app
opens straight into `/listen`.

---

## 4. Join from another device

### With the LastWave app (highest quality)

1. Host opens **Jam**, creates a room, and enables **Allow browser guests** if
   browser listeners should be able to join.
2. Share the room code, or the invite link:
   `https://your-pc.tailnet-name.ts.net/?code=WAVE88`.
3. Guest opens LastWave → **Jam** → enters the code.
   - If the app cannot discover the PC over LAN, enter the PC’s `100.x`
     Tailscale address when pairing/syncing.

### With only a browser (PWA)

1. Open:
   `https://your-pc.tailnet-name.ts.net/listen?code=WAVE88`
2. Enter a display name and tap **Join room**.
3. Tap **Tap to listen** once. Mobile browsers require a gesture before audio.
4. The browser follows the host’s play/pause/seek/queue and can use chat.
   In a collaborative room it can also play/pause/seek/skip.

Browser guests hear the YouTube version of the current song, not the host’s
local FLAC/DAC output. That is the trade-off for zero-install listening.

---

## 5. Onyx Hub sync between phone and PC when away from home

If you use **Onyx Account & Sync** (playlists, likes, play counts) between the
Android app and Onyx Desktop:

1. Install Tailscale on both devices and sign in to the same tailnet.
2. On the PC, keep Onyx Desktop running. It advertises its LAN, virtual and
   Tailscale addresses to the Hub.
3. Pair once on the same Wi-Fi if possible:
   **Onyx Desktop → Settings → Integrations → Onyx Account & Sync → Pair another device**.
4. Copy the PC’s `100.x` Tailscale address and the short pairing code into the
   phone when prompted.
5. Away from home, leave Tailscale connected on the phone. Onyx tries the LAN
   address first and falls back to the `100.x` address automatically.

If the phone still says “No nearby Onyx Hub”, check:

- Tailscale is **Connected** on both devices (not just installed).
- Both devices are in the same tailnet.
- The PC firewall allows the Onyx Hub port on the Tailscale interface.
- You entered the `100.x` address, not `localhost` or the home LAN IP.

---

## 6. Safety notes

- Tailscale keeps the server private to your tailnet. `tailscale funnel` makes
  it public; use it only for rooms you are willing to share.
- Room codes are short and are not passwords. Don’t post public funnel links in
  large public channels unless the room is meant to be public.
- The server keeps rooms in memory only. A restart ends active rooms.
- Browser guests receive only the current/next track stream, not your library.
