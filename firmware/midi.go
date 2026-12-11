package main

//this is tinygo, so vs code might complain

import (
	"machine/usb/adc/midi"
)

const (
	cable   = 0
	channel = 1
)

var (
	m = midi.Port()
)

func updateMidi(changes []change) {
	for _, changed := range changes {
		if changed.position < 0 || changed.position > 127 {
			continue
		}
		println("Encoder", changed.index+1, "changed. Position:", changed.position, "Pressed:", changed.pressed)
		m.ControlChange(cable, channel, uint8(changed.index), uint8(changed.position))
		if changed.pressed {
			m.ControlChange(cable, channel, uint8(changed.index+8), uint8(127))
		} else {
			m.ControlChange(cable, channel, uint8(changed.index+8), uint8(0))
		}
	}
}
