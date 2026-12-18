.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1824-bin .
test:
	go vet ./...
	go test ./... -count=1 -v
demo:
	./bin/ara1824 demo
grafico:
	./bin/ara1824 grafico assets/grafico.svg
serve:
	./bin/ara1824 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1824 grafico /tmp/ara1824-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1824-grafico-check.svg
	./bin/ara1824 demo > /dev/null
	./bin/ara1824 plan exemplo/passagem.json > /dev/null
clean:
	rm -f bin/.ara1824-bin
