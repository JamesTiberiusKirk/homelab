# OnScreen trial

Apply the org config first so Stackr generates the OIDC secret. Promote
`auth`, then `onscreen` in prod. Approve the render device if Stackr
requests it. Jellyfin and the media stack need no changes.

1. From the LAN, open https://onscreen.vulpe.dev and create the first local
   admin. Keep that account for recovery.
2. In Settings, set the public base URL to `https://onscreen.vulpe.dev`.
   Restart the OnScreen tile after saving. Version 3.2.1 builds its OIDC
   callback from the base URL at startup.
3. Enable OIDC in Settings. Use issuer `https://auth.vulpe.dev`, client ID
   `onscreen` and scopes `openid profile email`. Copy the generated client
   secret from the homelab org parameter `oidc.onscreen_client_secret`.
   Authelia has the callback `https://onscreen.vulpe.dev/api/v1/auth/oidc/callback`.
   Test in a private window before signing out of the admin account.
4. Add movies from `/media/Movies` and TV from `/media/tv_shows`. Set the
   TMDB key in the Stackr secret `onscreen.tmdb_api_key`.
5. Test direct play and then lower playback quality to force a transcode.
   Check the dashboard for hardware acceleration. If the render device
   is inaccessible, check the host grant and render group permissions.

## Library storage

Both tiles mount the five NAS folders read-only under `/source`.
The shared `onscreen-library` volume at `/media` holds links to media,
subtitles and audio. OnScreen writes its own artwork and metadata there.
Keep library paths under `/media`, including optional libraries at
`/media/Anime`, `/media/Anime_Shows` and `/media/Cartoons`.

The sync runs as UID 100 and GID 1000 every five minutes. It skips hidden
folders, samples and extras. An empty or unreadable source stops cleanup
for that folder. Only matching stale links are removed. Local artwork
and directories remain. Check the sync logs before rescanning after an outage.
OnScreen waits for the first complete sync at deployment.

Run tests in `library-sync` with `go test main.go main_test.go`.
