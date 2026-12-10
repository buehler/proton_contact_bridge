package main

/*
#include "common_types.h"
*/
import "C"
import (
	"proton_go_api_bridge/native/birthdays"
	"proton_go_api_bridge/native/contacts"
	"proton_go_api_bridge/native/database"

	_ "proton_go_api_bridge/native/logger"
)

//export InitializeDatabase
func InitializeDatabase(basePath *C.cchar_t) {
	p := C.GoString(basePath)
	database.SetupDB(p)
}

//export ResetDatabase
func ResetDatabase() {
	_ = birthdays.Instance.Quiesce(func() error {
		contacts.ContactWriteMu.Lock()
		defer contacts.ContactWriteMu.Unlock()
		database.Reset()
		return database.DatabaseError
	})
}
