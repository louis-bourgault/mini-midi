package main

import (
	"time"
)

func main() {
	time.Sleep(1 * time.Second)
	println("starting main loop")
	// getSettings()
	initDisplay()
	initEncoders()

	//the management of the display is done in the second core of the chip, and the main core manages encoders and midi output
	go displayLoop()
	for {
		time.Sleep(time.Millisecond)
		updateEncoders()
		go updateMidi() //seperate goroutine so we dont block the main loop, just let the scheduler handle this

	}
}
