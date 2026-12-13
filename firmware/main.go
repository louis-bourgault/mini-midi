package main

import (
	"time"
)

func main() {
	time.Sleep(3000 * time.Millisecond)
	//println("starting main loop")
	getSettings()
	//println("settings loaded")
	initDisplay()
	initEncoders()

	//the management of the display is done in the second core of the chip, and the main core manages encoders and midi output
	go displayLoop()
	go updateMidiLoop()
	for {
		// machine.AssignCore(0) //keep core 2 to just display
		time.Sleep(1 * time.Millisecond)
		updateEncoders()

	}
}
