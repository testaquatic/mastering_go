package main

import (
	"fmt"
	"log"
	"os"
	"path"
)

func main() {
	LOGFILE := path.Join(os.TempDir(), "mGo.log")
	f, err := os.OpenFile(LOGFILE, os.O_APPEND | os.O_CREATE | os.O_WRONLY, 0o644)

	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	LstdFlag := log.Ldate | log.Lshortfile
	iLog := log.New(f, "LNum", LstdFlag)
	iLog.Println("Mastering Go, 3rd edition!")

	iLog.SetFlags(log.Lshortfile | log.LstdFlags)
	iLog.Println("Another log entry!")
}