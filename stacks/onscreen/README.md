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
4. Add movies from `/media/Movies` and TV from `/media/tv_shows`. Both are
   read-only. Add metadata provider keys in Settings if needed.
5. Test direct play and then lower playback quality to force a transcode.
   Check the dashboard for hardware acceleration. If the render device
   is inaccessible, check the host grant and render group permissions.
