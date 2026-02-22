package main

import (
	"fmt"
	"bufio"
	"os"
)

func main(){
	
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		command := cleanInput(scanner.Text())[0]
		val, ok := getCommands()[command]
		if ok{
			val.callback()
		} else{
			fmt.Print("Unknown command\n")
		}
	}
}
