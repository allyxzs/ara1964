.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1964-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1964 demo
grafico:
	./bin/ara1964 grafico assets/grafico.svg
serve:
	./bin/ara1964 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1964 grafico /tmp/ara1964-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1964-grafico-check.svg
	./bin/ara1964 demo > /dev/null
	./bin/ara1964 balance exemplo/balance.json > /dev/null
clean:
	rm -f bin/.ara1964-bin
