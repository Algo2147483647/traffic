# Project update workflow

Default to updating only the changed component:
- Frontend UI: run npm run frontend:update; do not rebuild backend EXEs or Electron.
- Go backend: run npm run backend:update; do not rebuild frontend or Electron.
- Both: run both update commands.
- Electron shell, packaging changes, or an explicit release request: run npm run desktop:pack (or the requested installer target).
- Data/config-only changes do not require compilation.

Preserve the external-frontend-first, embedded-fallback behavior.
A backend-only build embeds the existing frontend build as its fallback; it must not run the frontend build.
Do not stop an active simulation automatically to replace a locked executable.
