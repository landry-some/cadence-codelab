export PATH := $(GOPATH)/bin:$(PATH)

.PHONY: helloworld bins


COMMON_SRC := $(shell find ./common -name "*.go")

mkbins:
	mkdir -p bins

helloworld: mkbins $(COMMON_SRC)
	go build -i -o bins/helloworld_starter helloworld/starter/main.go
	go build -i -o bins/helloworld_worker helloworld/worker/main.go

cli: mkbins $(COMMON_SRC)
	go build -i -o bins/cli tools/cli.go

eats: mkbins $(COMMON_SRC)
	go build -i -o bins/eats_worker eatsapp/worker/main.go
	go build -i -o bins/eats_server eatsapp/webserver/main.go

cron: mkbins $(COMMON_SRC)
	go build -i -o bins/cron_worker cron/worker/main.go
	go build -i -o bins/cron_starter cron/starter/main.go

bins: cli helloworld eats cron

complete-example:
	cp -r .standby/* ./

clean:
	rm -rf bins
