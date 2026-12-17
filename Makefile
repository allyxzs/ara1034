.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara1034-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara1034 demo

grafico:
	./bin/ara1034 grafico assets/grafico.svg

serve:
	./bin/ara1034 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara1034 grafico /tmp/ara1034-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1034-grafico-check.svg
	./bin/ara1034 demo > /dev/null
	./bin/ara1034 simular exemplo/cenario-exemplo.json > /dev/null

clean:
	rm -f bin/.ara1034-bin
