package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func HubCommand(hub *Hub, input *bufio.Reader) {
	fmt.Println(`
enter "help" to see command list.
`)
	for {
		fmt.Print("Hub: ")
		cmd, _ := input.ReadString('\n')
		cmd = strings.TrimSpace(cmd)
		cmdList := strings.Fields(cmd)

		switch cmdList[0] {
		case "list":
			if len(hub.registry) == 0 {
				fmt.Println("\nNo active Users online\n")
			} else {
				fmt.Println("\nList of active Users\n")
				count := 0
				for name, _ := range hub.registry {
					count++
					fmt.Printf("[%d] - %s\n\n", count, name)
				}
			}

		case "kick":
			var client string
			if len(cmdList) > 1 {
				client = cmdList[1]
			}

			if client == "all" {
				for user, _ := range hub.registry {
					select {
					case hub.unregister <- hub.registry[user]:
						fmt.Print(fmt.Sprintf("%s removed from the chat\n", user))
					}
				}
			} else if _, ok := hub.registry[client]; ok {
				select {
				case hub.unregister <- hub.registry[client]:
					hub.SendAll(fmt.Sprintf("%s removed from the chat by Hub\n", client))
					fmt.Print(fmt.Sprintf("%s removed from the chat\n", client))
				}
			}

		case "code":
			if len(cmdList) == 1 {
				fmt.Printf("Current code: %s\n", hub.chatType.joinCode)
			} else {
				hub.chatType.joinCode = cmdList[1]
				text := fmt.Sprintf("Private Chat code changed to -> '%s'\n", hub.chatType.joinCode)
				hub.SendAll(text)
				fmt.Print(text)
			}
		case "exit", "quit":
			os.Exit(0)
		}
	}
}
