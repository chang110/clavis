.PHONY: docs-check deploy-check license-check server-db-init server-dev server-test web-dev web-build

docs-check:
	node scripts/check-docs.mjs

deploy-check:
	node scripts/check-deploy.mjs

license-check:
	test -s LICENSE
	test -s THIRD_PARTY_NOTICES.md
	test -s web/LICENSE
	test -s web/README.md
	grep -q "MIT License" LICENSE
	grep -q "MIT License" web/LICENSE
	grep -q "Copyright (c) 2024-present, Vben" web/LICENSE
	grep -q "GoFrame" THIRD_PARTY_NOTICES.md
	grep -q "Vben" THIRD_PARTY_NOTICES.md
	grep -q "v5.7.0" web/README.md
	grep -q "vbenjs/vue-vben-admin" web/README.md
	! grep -R -n --include="*.ts" --include="*.vue" --include="*.html" --include="*.json" --include="*.js" --exclude-dir=node_modules --exclude-dir=dist --exclude-dir=.turbo -E "hm\.baidu\.com|_VBEN_ADMIN_PRO_APP_CONF_" web/apps/web-ele web/packages web/internal
	! grep -q "secure-ls" web/packages/stores/package.json web/pnpm-workspace.yaml web/pnpm-lock.yaml
	! test -e web/apps/web-ele/src/router/routes/modules/vben.ts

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
