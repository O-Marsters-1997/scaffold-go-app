web-install:
    bun install

assets:
    bun install
    bun run build

web-ci: web-install
    bun run lint
    bun run build
    bun test --pass-with-no-tests

web-fmt:
    bunx biome format --write .
