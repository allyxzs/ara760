.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara760-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara760 demo

grafico:
	./bin/ara760 grafico assets/grafico.svg

serve:
	./bin/ara760 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara760 grafico /tmp/ara760-grafico-check.svg
	diff assets/grafico.svg /tmp/ara760-grafico-check.svg
	./bin/ara760 demo > /dev/null
	./bin/ara760 simular exemplo/trafego.json > /dev/null
	./bin/ara760 simular --json exemplo/trafego.json > /dev/null

clean:
	rm -f bin/.ara760-bin
