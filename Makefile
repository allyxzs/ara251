.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara251-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara251 demo
grafico:
	./bin/ara251 grafico assets/grafico.svg
serve:
	./bin/ara251 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara251 grafico /tmp/grafico-251.svg
	diff assets/grafico.svg /tmp/grafico-251.svg
	./bin/ara251 demo > /dev/null
	./bin/ara251 analisar exemplo/mapa-exemplo.json > /dev/null
clean:
	rm -f bin/.ara251-bin
