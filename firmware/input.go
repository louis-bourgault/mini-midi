package main

import (
	"machine"
)

var encodersInitialised bool = false

type Encoder struct {
	switchPin machine.Pin
	APin      machine.Pin
	BPin      machine.Pin
	APrev     bool
	BPrev     bool
	Position  int
	Pressed   bool
}

var encoders [8]Encoder = [8]Encoder{
	{APin: machine.GP0, BPin: machine.GP1, switchPin: machine.GP18},
	{APin: machine.GP2, BPin: machine.GP3, switchPin: machine.GP19},
	{APin: machine.GP6, BPin: machine.GP7, switchPin: machine.GP20},
	{APin: machine.GP8, BPin: machine.GP9, switchPin: machine.GP21},
	{APin: machine.GP10, BPin: machine.GP11, switchPin: machine.GP22},
	{APin: machine.GP12, BPin: machine.GP13, switchPin: machine.GP26},
	{APin: machine.GP14, BPin: machine.GP15, switchPin: machine.GP27},
	{APin: machine.GP16, BPin: machine.GP17, switchPin: machine.GP28},
}

func initEncoders() {
	for i := 0; i < len(encoders); i++ {
		encoders[i].APin.Configure(machine.PinConfig{Mode: machine.PinInput})
		encoders[i].BPin.Configure(machine.PinConfig{Mode: machine.PinInput})
		encoders[i].switchPin.Configure(machine.PinConfig{Mode: machine.PinInputPullup})
	}
}
