---
name: solid-islands
description: Add or change a Solid island in demo. Use when editing web/src, adding an x-* element or a vite entry.
---

# Solid islands

1. Load `frontend-best-practices` and `htmx-go-templates`.
2. An island is a custom element in `web/src/<name>.tsx`; add its entry to `vite.config.ts`.
3. Place it from a `.gohtml` template with fallback text and a script tag for its bundle.
4. Keep logic that needs no DOM in a `.ts` file with a `bun test`.
5. `just web-ci`.
