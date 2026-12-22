.PHONY: fmt init-problem

fmt:
	go fmt ./...

# 例: make init-problem lang=go problem="200. Number of Islands"
lang ?= go
init-problem:
	@test -n "$(problem)" || { echo 'usage: make init-problem lang=go problem="200. Number of Islands"' >&2; exit 1; }
	@scripts/init-problem.sh "$(lang)" "$(problem)"
