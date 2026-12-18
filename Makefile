.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1716-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1716 demo
grafico:
	./bin/ara1716 grafico assets/grafico.svg
serve:
	./bin/ara1716 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1716 grafico /tmp/ara1716-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1716-grafico-check.svg
	./bin/ara1716 demo > /dev/null
	./bin/ara1716 plan exemplo/yoga.json > /dev/null
clean:
	rm -f bin/.ara1716-bin
