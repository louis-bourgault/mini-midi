package main

//this is tinygo, so vs code might complain

import (
	"machine/usb/adc/midi"
	"time"
)

const (
	cable   = 0
	channel = 1
)

var (
	m               = midi.Port()
	lastEncoders    [8]Encoder
	currentEncoders [8]Encoder
)

func updateMidi() {
	encodersMutex.RLock()
	currentEncoders = encoders //we do a copy rather than accessing it in the loop to avoid locking the mutex for too long (idk how long it takes to send midi but ram is plentiful)
	encodersMutex.RUnlock()

	settingsMutex.RLock()
	currentChannel := settings.Options[0]
	settingsMutex.RUnlock()

	for i := 0; i < len(currentEncoders); i++ {
		if currentEncoders[i].Position != lastEncoders[i].Position {
			// //println("sending midi for encoder", i+1, "position", currentEncoders[i].Position)
			m.ControlChange(cable, currentChannel, uint8(i), uint8(currentEncoders[i].Position))
			// lastEncoders[i].Position = currentEncoders[i].Position
		}
		if currentEncoders[i].Pressed != lastEncoders[i].Pressed {
			// //println("sending midi for encoder", i+1, "pressed", currentEncoders[i].Pressed)
			if currentEncoders[i].Pressed {
				m.ControlChange(cable, currentChannel, uint8(i+8), 127) //send 127 for pressed
			} else {
				m.ControlChange(cable, currentChannel, uint8(i+8), 0) //send 0 for released
			}
		}
	}
	lastEncoders = currentEncoders
}

func updateMidiLoop() {
	// machine.AssignCore(0)
	time.Sleep(10 * time.Millisecond) //for encoders to init
	for {
		time.Sleep(10 * time.Millisecond)
		updateMidi()

	}
}
