# ARA 1428 Spacesuit Systems (Go, stdlib only)
.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1428-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1428 demo
grafico:
	./bin/ara1428 grafico assets/grafico.svg
serve:
	./bin/ara1428 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1428 grafico /tmp/ara1428-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1428-grafico-check.svg
	./bin/ara1428 demo > /dev/null
	./bin/ara1428 check exemplo/suit.json > /dev/null
clean:
	rm -f bin/.ara1428-bin
