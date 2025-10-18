dev:
	CompileDaemon -command="./MoneyManagerBackend"

build:
	go build -o MoneyManagerBackend

run:
	./MoneyManagerBackend