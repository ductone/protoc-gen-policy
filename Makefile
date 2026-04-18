MAKEFLAGS += --no-builtin-rules
MAKEFLAGS += --no-builtin-variables

.PHONY: build
build:
	mkdir -p build
	go build -mod=readonly -v -o build/ .

.PHONY: generate
generate: build
	buf generate protos
	protoc -I=protos -I=example \
		--go_out=example --go_opt=paths=source_relative \
		--plugin=protoc-gen-policy=./build/protoc-gen-policy \
		--policy_out=example --policy_opt=paths=source_relative \
		example/example.proto

.PHONY: test
test:
	go test -v ./...

.PHONY: test-example
test-example:
	cd example && go test -v

.PHONY: test-all
test-all: test test-example

.PHONY: fmt
fmt:
	buf format -w

.PHONY: lint
lint:
	buf lint ./protos

GOMOD_DIRS := . ./policy ./example
ADDDEP_TARGET := $(addprefix adddep_, $(GOMOD_DIRS))
UPDATEDEP_TARGET := $(addprefix updatedep_, $(GOMOD_DIRS))

${ADDDEP_TARGET}:
	cd $(@:adddep_%=%) && go mod tidy -v

${UPDATEDEP_TARGET}:
	cd $(@:updatedep_%=%) && go get -d -u ./...
	cd $(@:updatedep_%=%) && go mod tidy -v


.PHONY: $(ADDDEP_TARGET)
adddep: $(ADDDEP_TARGET)
	go mod vendor

.PHONY: ${UPDATEDEP_TARGET}
updatedeps: ${UPDATEDEP_TARGET}
	go mod vendor