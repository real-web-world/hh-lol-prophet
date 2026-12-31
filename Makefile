.PHONY: default build build-linux test vet lint lint-fix upx clean

GIT_COMMIT=`git rev-list -1 HEAD`
BUILD_TIME=`date '+%Y-%m-%d_%H:%M:%S%z'`
BUILD_USER?=`whoami`
LDFLAGS=-s -w \
	-X github.com/real-web-world/hh-lol-prophet.Commit=$(GIT_COMMIT) \
	-X github.com/real-web-world/hh-lol-prophet.BuildTime=$(BUILD_TIME) \
	-X github.com/real-web-world/hh-lol-prophet.BuildUser=$(BUILD_USER)
# Windows 编译为 GUI 子系统（无控制台黑框）；输出由 platform.SetupConsole 接管。
WINDOWS_LDFLAGS=$(LDFLAGS) -H=windowsgui

default: build

build:
	@mkdir -p bin
	@CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags "$(WINDOWS_LDFLAGS)" \
		-o bin/hh-lol-prophet.exe ./cmd/hh-lol-prophet

build-linux:
	@mkdir -p bin
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" \
		-o bin/hh-lol-prophet ./cmd/hh-lol-prophet

test:
	go test -race ./...

vet:
	go vet ./...

lint: .golangci.yml
	golangci-lint run

lint-fix: .golangci.yml
	golangci-lint run --fix

upx: build
	upx --best ./bin/hh-lol-prophet.exe

clean:
	@rm -f bin/hh-lol-prophet.exe bin/hh-lol-prophet
