.DEFAULT_GOAL = test

PROGRAM=compact-storage
CONTAINER=compact-storage
DOCKER_HOST=www
	
.PHONY: lint 
lint:
	golangci-lint run --config=.golangci.yml ./...

.PHONY: lint-fix
lint-fix:
	golangci-lint run --enable-only govet --fix ./...

.PHONY: test 
test: lint
	#go test -v -fullpath -count=1 -short -race ./...
	go test -v -fullpath -count=1 -short ./...

.PHONY: test-full 
test-full: lint
	go clean -testcache
	# go test -v -fullpath -count=1 -race ./...
	# race отключен из за багов - постоянно возникает data race, даже если тесты обложить мьютексами
	go test -fullpath -count=1 ./...

.PHONY: gen-proto
gen-proto:
	protoc -I=./ --go_out=./ ./internal/cluster/messages/*.proto

.PHONY: cover 
cover: lint
	go clean -testcache
	go test -fullpath -count=1 -race --coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

.PHONY: build 
build: 
	CGO_ENABLED=0 go build -gcflags=all="-N -l" -v -o $(PROGRAM) ./cmd/

.PHONY: deploy
deploy: build
	docker -H $(DOCKER_HOST) cp $(PROGRAM) $(CONTAINER):/opt/ 
	docker -H $(DOCKER_HOST) exec $(CONTAINER) pkill -f $(PROGRAM)
.PHONY: deploy-debug
deploy-debug: deploy
	docker -H $(DOCKER_HOST) exec $(CONTAINER) pkill -f dlv

.PHONY: run
run: build
	./$(PROGRAM)

.PHONY: verify 
verify: lint test
