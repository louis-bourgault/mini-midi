package main

import (
	"machine"
	"sync"
	"time"
)

var encodersInitialised bool = false
var timeSettingsKeysPressed int64 = 0 //ms
var tempSettings Settings

type Encoder struct {
	switchPin   machine.Pin
	APin        machine.Pin
	BPin        machine.Pin
	APrev       bool
	BPrev       bool
	QuarterStep int8
	Position    int
	Pressed     bool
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

var encodersMutex = sync.RWMutex{}

var lastChangedEncoder int = -1 //should be -1, just to test
var lastChangedEncoderTime time.Time
var lastChangedEncoderMutex = sync.RWMutex{}
var settingsButtonStableHigh = true
var settingsButtonCandidateHigh = true
var settingsButtonCandidateSince time.Time
var settingsButtonArmed bool

const settingsButtonDebounce = 25 * time.Millisecond

var quadratureTransitions = [16]int8{
	0, 1, -1, 0,
	-1, 0, 0, 1,
	1, 0, 0, -1,
	0, -1, 1, 0,
}

func initEncoders() {
	settingsMutex.RLock()
	initPos := settings.Options[2]
	settingsMutex.RUnlock()
	encodersMutex.Lock()
	defer encodersMutex.Unlock()
	for i := 0; i < len(encoders); i++ {
		encoders[i].APin.Configure(machine.PinConfig{Mode: machine.PinInputPullup})
		encoders[i].BPin.Configure(machine.PinConfig{Mode: machine.PinInputPullup})
		encoders[i].switchPin.Configure(machine.PinConfig{Mode: machine.PinInputPullup})
		encoders[i].APrev = encoders[i].APin.Get()
		encoders[i].BPrev = encoders[i].BPin.Get()
		if initPos == initialValue1 {
			encoders[i].Position = 1
		} else if initPos == initialValue64 {
			encoders[i].Position = 64
		} else if initPos == initialValue127 {
			encoders[i].Position = 127
		}

	}
}

type change struct {
	index    int
	position int
	pressed  bool
}

func resetSettingsButtonDebounce() {
	high := encoders[0].switchPin.Get()
	settingsButtonStableHigh = high
	settingsButtonCandidateHigh = high
	settingsButtonCandidateSince = time.Now()
	settingsButtonArmed = high
}

func settingsButtonPressed() bool {
	high := encoders[0].switchPin.Get()
	now := time.Now()
	if high != settingsButtonCandidateHigh {
		settingsButtonCandidateHigh = high
		settingsButtonCandidateSince = now
		return false
	}
	if high == settingsButtonStableHigh || now.Sub(settingsButtonCandidateSince) < settingsButtonDebounce {
		return false
	}

	settingsButtonStableHigh = high
	if high {
		settingsButtonArmed = true
		return false
	}
	if settingsButtonArmed {
		settingsButtonArmed = false
		return true
	}
	return false
}

func updateEncoders() {
	//basically if we're in settings mode, we dont want to change the state of the encoder at all, we just want to divert it for the settings menus instead
	//runs every loop
	var changes [8]change
	changeCount := 0
	settingsMutex.Lock()
	tempSettings = settings
	settingsMutex.Unlock()

	encodersMutex.Lock()

	for i := 0; i < len(encoders); i++ {
		aState := encoders[i].APin.Get()
		bState := encoders[i].BPin.Get()
		var switchState bool

		if settingsOpen == true {
			if i == 0 {
				if settingsButtonPressed() {
					nextSetting()
				}

				switchState = encoders[i].Pressed //dont change the pressed state when in settings mode, just use it to advance the setting
			} //invert because pullup
		} else {
			switchState = !encoders[i].switchPin.Get()
		}

		if aState != encoders[i].APrev || bState != encoders[i].BPrev || switchState != encoders[i].Pressed {
			previousState := uint8(0)
			if encoders[i].APrev {
				previousState |= 2
			}
			if encoders[i].BPrev {
				previousState |= 1
			}
			currentState := uint8(0)
			if aState {
				currentState |= 2
			}
			if bState {
				currentState |= 1
			}

			if previousState^currentState == 3 {
				encoders[i].QuarterStep = 0
			} else {
				encoders[i].QuarterStep += quadratureTransitions[previousState*4+currentState]
				if encoders[i].QuarterStep >= 4 {
					if settingsOpen == true {
						if i == 0 {
							advanceSettingIndex()
						}
					} else {
						if encoders[i].Position < 127 {
							encoders[i].Position += (int(tempSettings.Options[1]) + 1)
						}

					}
					encoders[i].QuarterStep -= 4
				} else if encoders[i].QuarterStep <= -4 {
					if settingsOpen == true {
						if i == 0 {
							previousSettingIndex()
						}
					} else {
						if encoders[i].Position > 1 {
							encoders[i].Position -= (int(tempSettings.Options[1]) + 1)
						}
					}
					encoders[i].QuarterStep += 4
				}
			}

			if encoders[i].Position < 1 {
				encoders[i].Position = 1
			} else if encoders[i].Position > 127 {
				encoders[i].Position = 127
			}

			encoders[i].APrev = aState
			encoders[i].BPrev = bState
			encoders[i].Pressed = switchState

			lastChangedEncoderMutex.Lock()
			lastChangedEncoder = i
			lastChangedEncoderTime = time.Now()
			lastChangedEncoderMutex.Unlock()

			changes[changeCount] = change{
				index:    i,
				position: encoders[i].Position,
				pressed:  encoders[i].Pressed,
			}
			changeCount++
		}
	}
	if encoders[0].Pressed && encoders[4].Pressed {
		if timeSettingsKeysPressed == 0 {
			timeSettingsKeysPressed = time.Now().UnixMilli()
		}
		if time.Now().UnixMilli()-timeSettingsKeysPressed > 3000 && settingsOpen == false { //if encoders 1 and 5 are pressed for 5 secs, open settings menu
			settingsMutex.Lock()
			settingsOpen = true
			settingsMutex.Unlock()
			encoders[0].Pressed = false
			encoders[4].Pressed = false
			timeSettingsKeysPressed = 0
			resetSettingsButtonDebounce()
		}

	} else {
		timeSettingsKeysPressed = 0
	}
	encodersMutex.Unlock()

	// for _, changed := range changes[:changeCount] {
	// //println("Encoder", changed.index+1, "changed. Position:", changed.position, "Pressed:", changed.pressed)
	// }
}
