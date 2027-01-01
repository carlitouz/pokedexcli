package main

func main() {
	cfg := config{
		commands: getCommands(), // initialize the config struct and generate the commands into commands field.
		next:     "not started"}
	startRepl(&cfg) // startRepl accepts a pointer to a config, so pass in the address of that config.
}
