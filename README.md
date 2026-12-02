# Go Forum

![Go 1.26.1 or later](https://img.shields.io/badge/Go-1.26.1%2B-00ADD8?logo=go&logoColor=white)
![TLS over TCP](https://img.shields.io/badge/Transport-TLS%20over%20TCP-2563EB)
![Standard library only](https://img.shields.io/badge/Dependencies-Go%20standard%20library-374151)

Go Forum is a real-time, single-room chat server written in Go. The host selects a public or join-code-protected room at startup and moderates it from the server console. Participants connect over TLS, choose a username, and exchange messages in the shared room.

## ✨ Features

- **Public and private rooms** with one room per server process. Private rooms ask participants for a shared join code.
- **Live chat** with timestamped messages, join and leave announcements, and a list of connected usernames.
- **Host controls** for listing users, removing users, updating the join code, and stopping the server.
- **Simple client protocol** with plain-text input and newline-delimited JSON output over TLS.

## 🚀 Quick start

You’ll need **Go 1.26.1 or later**, **OpenSSL** available as `openssl`, and a free **TCP port 443**. The listener address is fixed at `:443`. On systems that restrict low-numbered ports, the server process needs permission to bind it.

### 1. Clone the repository and generate a local certificate

```sh
git clone https://github.com/devvyhac/go-forum.git
cd go-forum
openssl req -x509 -newkey rsa:2048 -sha256 -nodes -days 30 -keyout key.pem -out cert.pem -subj "/CN=localhost" -addext "subjectAltName=DNS:localhost"
```

The server reads `cert.pem` and `key.pem` from its working directory. This command creates a self-signed certificate for local development. Keep the unencrypted `key.pem` out of version control.

### 2. Start the server

```sh
go run .
```

Press **Enter** at the startup prompt for a public room, or enter a six-character code for a private room. The prompt asks for six characters, but the server accepts any nonempty trimmed code. Keep this terminal open for host commands.

### 3. Connect from another terminal

From the same directory, run:

```sh
openssl s_client -connect localhost:443 -servername localhost -verify_hostname localhost -verify_return_error -CAfile cert.pem -quiet
```

Enter a username when the server sends its prompt, then enter the join code if requested. Send a message by typing a line and pressing **Enter**. Open a second client with a different username to see messages appear in both terminals. Press **Ctrl+C** in a client terminal to disconnect.

## 💬 Commands

### Participant commands

| Command | Action |
| --- | --- |
| `/help`, `/info` | Show the in-chat command summary. |
| `/users` | List the usernames currently in the room. |

The help response also lists `/exit`, which the server currently handles as a regular chat message.

### Host console commands

| Command | Action |
| --- | --- |
| `help`, `info` | Show host command help. |
| `users`, `list`, `show` | List active usernames. |
| `kick <username>` | Remove a user from the room. Aliases are `boot` and `chase`. |
| `kick all` | Remove all users. The targets `a` and `everybody` also select all users. |
| `code <new_code>` | Update the join code. Alias is `private`. |
| `exit`, `quit` | Stop the server. |

Changing the join code broadcasts the new code to connected users. Room mode is selected at startup. Entering a single-character argument to `code` displays the current code.

## 🔌 Client protocol

Connect over TLS and send one plain-text line per username, join code, chat message, or participant command. Usernames are trimmed and must be nonempty, at most 15 bytes, and absent from the active user list when checked.

Server frames are newline-delimited JSON in normal operation. Field names use the capitalization shown below.

| Frame type | Fields | Meaning |
| --- | --- | --- |
| `prompt` | `Type`, `Status`, `Message` | Requests a username or join code. |
| `auth_success` | `Type`, `Status`, `Message` | Confirms a successful join. |
| `chat` | `Type`, `Sender`, `Content`, `Time` | Broadcasts a participant’s message to the room, including the sender. |
| `event` | `Type`, `Sender`, `Content`, `Time` | Announces room activity such as joins and departures. |
| `command` | `Type`, `Sender`, `Content`, `Time` | Returns the result of a participant command to the requesting client. |

Handshake frames currently leave `Status` empty. A terminal join-code rejection is sent as plain text before the server closes the connection. Message timestamps use Go’s RFC 3339 JSON representation.

```json
{"Type":"chat","Sender":"alex","Content":"Hello, everyone!","Time":"2026-01-01T12:00:00Z"}
```

## 🛠️ Architecture and development

The server uses Go’s standard library for TLS (`crypto/tls`), line-oriented I/O (`bufio`), and JSON (`encoding/json`). Goroutines handle each accepted connection and its read and write loops. The central hub uses channels for registration, removal, username checks, and chat fan-out, with buffered outbound queues for clients.

| File | Responsibility |
| --- | --- |
| [`main.go`](main.go) | Application entry point. |
| [`hub.go`](hub.go) | Room setup, certificate loading, TLS listener, and connection acceptance. |
| [`helpers.go`](helpers.go) | Username and join-code checks, handshake, and JSON encoding. |
| [`methods.go`](methods.go) | Client read and write loops, message delivery, and hub event processing. |
| [`hub_cmd.go`](hub_cmd.go) | Host console and moderation commands. |
| [`structures.go`](structures.go) | Hub, client, and protocol data types. |

```sh
go build -o go-forum .
go test ./...
go vet ./...
```

On Windows, use `go build -o go-forum.exe .` to produce an executable with the standard extension. The repository currently has no automated test files. To check chat behavior manually, connect two clients, send a message, and try `/users` and the host’s `users` command. Restart in private mode to check the join-code prompt.

## 📌 Current scope

The repository contains the chat server. It uses an in-memory roster and a shared code for private rooms. Chat history and user accounts are outside the current implementation. Under load, the hub can drop messages or remove clients whose outbound buffers fill up.
