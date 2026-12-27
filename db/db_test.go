package db

import (
	"testing"

	"github.com/jinzhu/gorm"
)

func TestGetDBBeforeConnect(t *testing.T) {
	if GetDB() != nil {
		t.Fatal("expected no connection before Connect")
	}
}

func TestGetDBReturnsConnection(t *testing.T) {
	original := db
	defer func() { db = original }()
	connection := &gorm.DB{}
	db = connection
	if GetDB() != connection {
		t.Fatal("GetDB returned a different connection")
	}
}
