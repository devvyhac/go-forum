package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

func HubCommand(hub *Hub, input *bufio.Reader) {
	fmt.Print(`
enter "help" to see command list.

`)
	for {
		fmt.Print("Hub: ")
		inputStr, _ := input.ReadString('\n')
		inputStr = strings.TrimSpace(inputStr)
		args := strings.Fields(inputStr)

		cmd := args[0]
		str := ""

		if len(args) > 1 {
			str = strings.TrimSpace(strings.Join(args[1:], " "))
		}

		switch cmd {
		case "users", "list", "show":
			if len(hub.registry) == 0 {
				fmt.Print("\nNo active Users online\n")
			} else {
				fmt.Print("\nList of active Users\n")
				count := 0
				for name, _ := range hub.registry {
					count++
					fmt.Printf("[%d] - %s\n\n", count, name)
				}
			}

		case "kick", "boot", "chase":
			client := str

			if client == "" {
				continue
			}

			if client == "all" || client == "a" || client == "everybody" {
				for user, _ := range hub.registry {
					hub.unregister <- hub.registry[user]
					fmt.Printf("%s removed from the chat\n", user)
				}
			} else if _, ok := hub.registry[client]; ok {
				hub.unregister <- hub.registry[client]
				hub.SendAll(fmt.Sprintf("%s removed from the chat by Hub\n", client))
				fmt.Printf("%s removed from the chat\n", client)
			}

		case "code", "private":
			if len(str) == 1 {
				fmt.Printf("Current code: %s\n", hub.chatType.joinCode)
			} else {
				hub.chatType.joinCode = str
				text := fmt.Sprintf("Private Chat code changed to -> '%s'\n", hub.chatType.joinCode)
				hub.SendAll(text)
				fmt.Print(text)
			}
		case "help", "info":
			helpStr := `
Available Commands:

help
	Display this help message.

users
	List all currently active users in the chat.

code <new_code>
	Change the current chat code to <new_code>.

	Example:
		code mynewroom

kick <username>
	Remove <username> from the chat.

	Example:
		kick john

Usage:
  <command> [arguments]
`
			fmt.Println(helpStr)
		case "exit", "quit":
			fmt.Println("Exiting program...")
			time.Sleep(time.Millisecond * 300)
			os.Exit(0)
		}
	}
}
