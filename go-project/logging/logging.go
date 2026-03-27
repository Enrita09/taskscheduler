package logging

import (
	"log"
	"os"
)

var Logger *log.Logger

func InitLogger() {
	file, err := os.OpenFile("scheduler.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err == nil {
		Logger = log.New(file, "[SCHEDULER] ", log.Ldate|log.Ltime|log.Lshortfile)
	} else {
		Logger = log.New(os.Stdout, "[SCHEDULER] ", log.Ldate|log.Ltime|log.Lshortfile)
		Logger.Println("Failed to log to file, using default stdout")
	}
}
