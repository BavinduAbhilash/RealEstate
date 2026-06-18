# UI Split

`walkestate-sri-lanka/` is the visual source of truth. Do not edit it when making product app changes.

The runnable UI is split into two Vite apps inside `frontend/`:

- `frontend/`: buyer and owner experience.
- `frontend/admin-panel`: admin-only management experience.

Both apps import the reference CSS, components, data, and types:

- `walkestate-sri-lanka/src/index.css`
- `walkestate-sri-lanka/src/components/*`
- `walkestate-sri-lanka/src/data/*`
- `walkestate-sri-lanka/src/types.ts`

The files are copied into each app's `src/reference/` directory so bundlers resolve React and Tailwind correctly, while the original `walkestate-sri-lanka/` folder remains unchanged.

## Ports

- Public web: `http://127.0.0.1:3000`
- Admin panel: `http://127.0.0.1:3002`

If a port is already in use locally, pass another port to the script:

```powershell
.\scripts\start-public-web.ps1 -Port 3001
.\scripts\start-admin-panel.ps1 -Port 3003
```

## Admin Access

The admin panel has a separate local access gate controlled by:

- `VITE_ADMIN_ACCESS_REQUIRED`
- `VITE_ADMIN_ACCESS_CODE`

The local default access code is `walkestate-admin-local`.

For production, deploy the admin app behind an admin-only host, identity-aware proxy, VPN, or gateway-level Firebase custom-claim check. The client-side access code is only a local/dev boundary.

## Mobile

The split apps rely on the reference Tailwind responsive classes. The admin reference component already switches from side rail to horizontal rail on smaller screens.
