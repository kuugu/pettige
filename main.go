package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	host := os.Getenv("HOST_NAME")
	user := os.Getenv("USER_NAME")
	password := os.Getenv("USER_PASSWORD")
	port, err := strconv.Atoi(os.Getenv("HOST_PORT"))
	if err != nil {
		fmt.Printf("Error converting port parameter to integer: %s\n", err)
	}

	// Create SSH client configuration
	config := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.Password(password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // FIXME: this is unsafe, check why and do the right thing.
	}

	// Connect to the SSH server
	conn, err := ssh.Dial("tcp", fmt.Sprintf("%s:%d", host, port), config)
	if err != nil {
		fmt.Println("Failed to connect to SSH server:", err)
		return
	}
	defer conn.Close()

	session, err := conn.NewSession()
	if err != nil {
		log.Fatalf("Failed to create session: %v", err)
	}
	defer session.Close()

	// 4. Capture standard output
	var stdoutBuf bytes.Buffer
	session.Stdout = &stdoutBuf

	// 5. Run the "date" command
	cmd := "date"
	err = session.Run(cmd)
	if err != nil {
		log.Fatalf("Failed to run command '%s': %v", cmd, err)
	}

	// 6. Print the output
	fmt.Printf("Remote command output:\n%s", stdoutBuf.String())

	// Open SFTP session
	sftpClient, err := sftp.NewClient(conn)
	if err != nil {
		fmt.Println("Failed to open SFTP session:", err)
		return
	}
	defer sftpClient.Close()

	// Now you can perform SFTP operations using the sftpClient
}
