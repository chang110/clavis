.PHONY: docs-check license-check server-db-init server-dev server-test web-dev web-build

docs-check:
	node scripts/check-docs.mjs

license-check:
	test -s LICENSE
	test -s THIRD_PARTY_NOTICES.md
	grep -q "MIT License" LICENSE
	grep -q "GoFrame" THIRD_PARTY_NOTICES.md
	grep -q "Vben" THIRD_PARTY_NOTICES.md

server-db-init:
	cd server && go run main.go db:init

server-dev:
	cd server && go run main.go

server-test:
	cd server && go vet ./... && go test ./...

web-dev:
	cd web && pnpm dev:ele

web-build:
	cd web && pnpm check:type && pnpm build:ele
