package main

func main() {
	cfg := &config{
		Commands: getCommands(),
	}
	startRepl(cfg)
}

