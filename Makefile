SHELL := /bin/sh
GO ?= go
NPM ?= npm

SERVICES := gateway user-service doctor-service department-service prescription-service order-service visit-service payment-service

.PHONY: help infra-up infra-down build vet test tidy web-install web-build web-dev run-% clean

help:
	@echo "make infra-up     启动 MySQL/Redis（docker compose）"
	@echo "make infra-down   停止依赖组件"
	@echo "make build        编译所有服务到 bin/"
	@echo "make vet          静态检查所有服务"
	@echo "make web-build    构建前端"
	@echo "make run-<name>   运行单个服务，例如 make run-gateway"

infra-up:
	docker compose up -d mysql redis

infra-down:
	docker compose down

build:
	@mkdir -p bin
	@set -e; for s in $(SERVICES); do echo "==> building $$s"; (cd $$s && $(GO) build -o ../bin/$$s ./cmd); done

vet:
	@set -e; for s in $(SERVICES) pkg; do echo "==> vet $$s"; (cd $$s && $(GO) vet ./...); done

test:
	@set -e; for s in $(SERVICES) pkg; do echo "==> test $$s"; (cd $$s && $(GO) test ./...); done

tidy:
	@set -e; for s in $(SERVICES) pkg; do echo "==> tidy $$s"; (cd $$s && $(GO) mod tidy); done

web-install:
	cd yiliao_web && $(NPM) install

web-build:
	cd yiliao_web && $(NPM) run build

web-dev:
	cd yiliao_web && $(NPM) run dev

run-%:
	cd $* && $(GO) run ./cmd

clean:
	rm -rf bin
