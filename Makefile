.PHONY: build run list test clean

build:
	mkdir -p bin
	go build -o ./bin/plugin-runner ./cmd/plugin-runner
	go build -o ./bin/text_length ./plugins/text_length
	go build -o ./bin/word_count ./plugins/word_count
	go build -o ./bin/sensitive_check ./plugins/sensitive_check

run:
	./bin/plugin-runner --input ./examples/input.json

list:
	./bin/plugin-runner --list

test: build run

clean:
	rm -f ./bin/plugin-runner
	rm -f ./bin/text_length
	rm -f ./bin/word_count
	rm -f ./bin/sensitive_check
