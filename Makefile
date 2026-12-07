build-frontend:
	cd frontend && pnpm install && pnpm run build

embed: build-frontend
	rm -rf cmd/http/dist
	cp -r frontend/dist cmd/http/dist

build: embed
	go build -o geo-auditor ./cmd/http/

run: build
	./geo-auditor

dev:
	@echo "Run 'cd frontend && pnpm run dev' in one terminal"
	@echo "Run 'go run ./cmd/http/' in another (with frontend/dist present)"
	@echo "Or use: make build && make run"

clean:
	rm -f geo-auditor
	rm -rf cmd/http/dist
	rm -rf frontend/dist
	rm -rf frontend/node_modules
