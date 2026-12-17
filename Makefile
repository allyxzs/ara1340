.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1340-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1340 demo
grafico:
	./bin/ara1340 grafico assets/grafico.svg
serve:
	./bin/ara1340 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1340 grafico /tmp/ara1340-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1340-grafico-check.svg
	./bin/ara1340 demo > /dev/null
	./bin/ara1340 curate exemplo/catalogo.json > /dev/null
clean:
	rm -f bin/.ara1340-bin
