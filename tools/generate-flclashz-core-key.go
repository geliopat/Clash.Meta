//go:build ignore

// Run locally, outside the repository, to provision an independent release key.
// Only the public key is printed. The private seed file must never be committed.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	out := flag.String("out", "", "new private seed file in your private user directory")
	flag.Parse()
	if *out == "" || !filepath.IsAbs(*out) {
		fmt.Fprintln(os.Stderr, "Provide an absolute path outside the repository using -out")
		os.Exit(2)
	}
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	file, err := os.OpenFile(*out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		panic(err)
	}
	_, err = fmt.Fprintln(file, base64.StdEncoding.EncodeToString(private.Seed()))
	if err != nil {
		_ = file.Close()
		panic(err)
	}
	if err = file.Sync(); err != nil {
		_ = file.Close()
		panic(err)
	}
	if err = file.Close(); err != nil {
		panic(err)
	}
	fmt.Println(base64.StdEncoding.EncodeToString(public))
}
