.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1180-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1180 demo
grafico:
	./bin/ara1180 grafico assets/grafico.svg
serve:
	./bin/ara1180 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1180 grafico /tmp/ara1180-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1180-grafico-check.svg
	./bin/ara1180 demo > /dev/null
	./bin/ara1180 review exemplo/registros.json > /dev/null
clean:
	rm -f bin/.ara1180-bin
