# Shortcuts. Everything here is also just `go run ./cmd/sush ...`.
ADDR ?= localhost:8080

.PHONY: serve build drafts test
serve:  ## preview at http://$(ADDR), rebuilding as you edit
	go run ./cmd/sush serve -addr $(ADDR)
drafts: ## preview including draft posts
	go run ./cmd/sush serve -addr $(ADDR) -drafts
build:  ## build public/ (fetches fresh GitHub data)
	go run ./cmd/sush build
test:
	go vet ./... && go test ./...
