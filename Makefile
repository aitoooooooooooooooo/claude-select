.PHONY: build install clean

# 编译到 ~/go/bin/cc
build:
	go build -o ~/go/bin/cc .

# install 与 build 相同
install: build

# 清理编译产物
clean:
	rm -f ~/go/bin/cc
