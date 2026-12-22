# Notebook Makefile
# 提供依赖安装、前端构建、后端构建、测试与多平台打包等常用操作。

APP        := notebook
VERSION    := v0.0.1
GO         ?= go
NPM        ?= npm
WEB_DIR    := notebook-web
BIN_DIR    := bin
ENTRY      := ./cmd/notebook
LDFLAGS    := -s -w

PLATFORMS  := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64

.PHONY: all help deps web build run dev dev-web test fmt vet tidy check build-all clean

all: build

help:
	@echo "Notebook $(VERSION) 常用命令："
	@echo "  make deps       安装前后端依赖"
	@echo "  make build      构建前端并编译后端二进制（含静态资源）"
	@echo "  make run        构建并启动服务"
	@echo "  make dev        启动后端开发服务（前端请另开 make dev-web）"
	@echo "  make dev-web    启动 Vite 前端开发服务器"
	@echo "  make test       运行 Go 单元测试"
	@echo "  make fmt        格式化 Go 代码"
	@echo "  make vet        执行 Go 静态检查"
	@echo "  make check      执行 fmt、vet 与 test"
	@echo "  make build-all  交叉编译 Windows / Linux / macOS 二进制"
	@echo "  make clean      清理构建产物"

deps:
	$(GO) mod download
	cd $(WEB_DIR) && $(NPM) install

web:
	cd $(WEB_DIR) && $(NPM) run build

build: web
	@mkdir -p $(BIN_DIR)
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(APP) $(ENTRY)

run: build
	cd $(BIN_DIR) && ./$(APP)

dev:
	$(GO) run $(ENTRY)

dev-web:
	cd $(WEB_DIR) && $(NPM) run dev

test:
	$(GO) test ./...

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

tidy:
	$(GO) mod tidy

check: fmt vet test

build-all: web
	@mkdir -p $(BIN_DIR)
	@for platform in $(PLATFORMS); do \
		os=$${platform%/*}; \
		arch=$${platform#*/}; \
		ext=""; \
		if [ "$$os" = "windows" ]; then ext=".exe"; fi; \
		echo "==> 构建 $$os/$$arch"; \
		GOOS=$$os GOARCH=$$arch $(GO) build -trimpath -ldflags "$(LDFLAGS)" \
			-o $(BIN_DIR)/$(APP)-$$os-$$arch$$ext $(ENTRY) || exit 1; \
	done
	@echo "==> 构建完成"
	@ls -lh $(BIN_DIR)

clean:
	rm -f $(APP) $(APP).exe notebook.db notebook.log
	rm -rf $(BIN_DIR)
	rm -rf $(WEB_DIR)/node_modules
	rm -rf ./internal/web/dist
