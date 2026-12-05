package main

import (
	"encoding/base64"
	"flag"
	"fmt"
	"os"

	"github.com/ViBiOh/flags"
	"github.com/ViBiOh/httputils/v4/pkg/e2e"
)

func main() {
	flagSet := flag.NewFlagSet("e2e", flag.ExitOnError)
	flagSet.Usage = flags.Usage(flagSet)

	action := flagSet.String("action", "encrypt", "Action to peform: encrypt, decrypt")
	key := flagSet.String("key", "", "Symmetric cipher key, at least 32 characters")
	payload := flagSet.String("payload", "", "Payload")
	filename := flagSet.String("file", "", "File to read or write")

	_ = flagSet.Parse(os.Args[1:])

	var err error

	switch *action {
	case "encrypt":
		if len(*filename) != 0 {
			err = encryptFile(*key, *payload, *filename)
		} else {
			err = encrypt(*key, *payload)
		}

	case "decrypt":
		if len(*filename) != 0 {
			err = decryptFile(*key, *filename)
		} else {
			err = decrypt(*key, *payload)
		}

	default:
		err = fmt.Errorf("unknown action %q", *action)
	}

	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
}

func encrypt(key, payload string) error {
	content, err := e2e.New(key).Encrypt([]byte(payload))
	if err != nil {
		return fmt.Errorf("encrypt: %w", err)
	}

	println(base64.RawStdEncoding.EncodeToString(content))

	return nil
}

func decrypt(key, payload string) error {
	content, err := base64.RawStdEncoding.DecodeString(payload)
	if err != nil {
		return fmt.Errorf("base64 decode: %w", err)
	}

	output, err := e2e.New(key).Decrypt(content)
	if err != nil {
		return fmt.Errorf("decrypt: %w", err)
	}

	println(string(output))

	return nil
}

func encryptFile(key, payload, filename string) error {
	content, err := e2e.New(key).Encrypt([]byte(payload))
	if err != nil {
		return fmt.Errorf("encrypt: %w", err)
	}

	return os.WriteFile(filename, content, 0o600)
}

func decryptFile(key, filename string) error {
	content, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("read file: %w", err)
	}

	output, err := e2e.New(key).Decrypt(content)
	if err != nil {
		return fmt.Errorf("decrypt: %w", err)
	}

	println(string(output))

	return nil
}
