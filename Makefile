.PHONY: build install run clean

build:
	go build .

install:
	go install .

run:
	go run .

clean:
	rm -f tdo
