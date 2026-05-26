.PHONY: build install clean

# 编译到 ~/go/bin/claude-select
build:
	go build -o ~/go/bin/claude-select .

# install 与 build 相同
install: build

# 清理编译产物
clean:
	rm -f ~/go/bin/claude-select
