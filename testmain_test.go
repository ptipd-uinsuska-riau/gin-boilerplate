package main

import (
	"os"
	"testing"
)

// TestMain memberi kunci JWT untuk uji lewat env. Kunci di config.test.yaml sengaja
// pendek: berkas itu publik, jadi tidak boleh lolos pagar boot di server.
func TestMain(m *testing.M) {
	if err := os.Setenv("GIN_BOILERPLATE_SECRETKEY", "kunci-khusus-uji-otomatis-0123456789"); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}
