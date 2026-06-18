# goxdgdesktop

Small Go helpers for Linux desktop integration.

This module collects the reusable XDG and desktop-entry plumbing shared by
desktop apps:

- parse, inspect, edit, and write `.desktop` files while preserving layout
- list `Desktop Action` entries
- handle `Exec=` command lines and desktop field codes
- find application desktop files through XDG data directories and Flatpak exports
- run host commands from inside Flatpak

The API is intentionally small and boring. App-specific policy should stay in
the app.
