.PHONY: audit
audit: 
	go mod tidy -diff
	go mod verify
	test -z "$(shell gofmt -l .)" 
	go vet ./...
	go run honnef.co/go/tools/cmd/staticcheck@latest -checks=all,-ST1000,-U1000 ./...
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

.PHONY: tidy
tidy:
	go mod tidy -v
	go fmt ./...

.PHONY: run
run:
	go run ./main.go

.PHONY: test
test:
	gotestsum -f testname

# Pass flags for `snowflake run`: make smoke FLAGS="-d sqlite3 --templ"
.PHONY: smoke
smoke:
	./scripts/smoke.sh $(FLAGS)

.PHONY: test.coverage
test.coverage:
	gotestsum --format testname -- -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

.PHONY: build
build:
	go build -o bin/main ./main.go

.PHONY: docs
docs:
	npx @memomori-app/elysium build docs -o site

# gitkumi/zerousers builds the docs from this repo's master on GitHub
.PHONY: docs.deploy
docs.deploy:
	npx --yes vercel@50.22.1 redeploy zerousers.com --scope takumi-itos-projects

.PHONY: build-all
build-all:
	@mkdir -p dist
	@echo "Building for multiple platforms.."
	GOOS=linux GOARCH=amd64 go build -o dist/snowflake_linux_amd64 ./main.go; \
	GOOS=linux GOARCH=arm64 go build -o dist/snowflake_linux_arm64 ./main.go; \
	GOOS=darwin GOARCH=amd64 go build -o dist/snowflake_darwin_amd64 ./main.go; \
	GOOS=darwin GOARCH=arm64 go build -o dist/snowflake_darwin_arm64 ./main.go; \
	GOOS=windows GOARCH=amd64 go build -o dist/snowflake_windows_amd64.exe ./main.go;
	@cd dist && sha256sum snowflake_* > SHA256SUMS
	@echo "Done! Binaries are in the dist/ directory"

.PHONY: tools.install
tools.install:
	@echo "Installing development tools.."
	@go install gotest.tools/gotestsum@latest
	@go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	@go install github.com/a-h/templ/cmd/templ@latest
	@echo "Development tools installed! Please reshim."

.PHONY: versions
versions:
	@git tag -l --sort=-v:refname | head -n 10

.PHONY: release.patch release.minor release.major
release.patch:
	@./scripts/release.sh patch
release.minor:
	@./scripts/release.sh minor
release.major:
	@./scripts/release.sh major
