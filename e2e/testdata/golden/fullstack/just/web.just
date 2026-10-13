web-install:
    bun install

web-dev:
    cd web && bun run dev

web-build:
    cd web && bun run build

web-check:
    cd web && bun run check

web-typecheck:
    cd web && bun run typecheck

web-ci: web-install web-check web-typecheck web-build
