.PHONY: help hot-ui server

help:
	@echo "Available targets:"
	@echo "  hot-ui  - Start the pflugerpreneur-ui dev server"
	@echo "  server  - Start the Go backend server"

hot-ui:
	cd pflugerpreneur-ui && npm run dev

server:
	cd server && go run ./cmd/server
