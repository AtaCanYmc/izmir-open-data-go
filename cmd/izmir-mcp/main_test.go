package main

import (
	"testing"

	izmir "github.com/AtaCanYmc/izmir-open-data-go"
)

func TestNewMCPServer(t *testing.T) {
	srv := newMCPServer(izmir.New())
	if srv == nil {
		t.Fatal("newMCPServer returned nil")
	}
}
