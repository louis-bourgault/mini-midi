package main

import (
	"image/color"
	"machine"
	"strconv"
	"time"

	"tinygo.org/x/drivers/ssd1306"
	"tinygo.org/x/tinyfont"
	"tinygo.org/x/tinyfont/freemono"
)

var display *ssd1306.Device
var displayInitialised bool = false
var lastDisplayedEncoder Encoder
var currentSettings Settings
var currentSettingOpen bool = false
var copyCurrentSettingIndex int = 0
var lastEncodersDisplay [8]Encoder
var currentEncodersDisplay [8]Encoder

func initDisplay() {

	i2c := machine.I2C0
	err := i2c.Configure(machine.I2CConfig{
		Frequency: 400 * machine.KHz,
		SDA:       machine.GP4,
		SCL:       machine.GP5, //check these
	})
	if err != nil {
		//println("I2C configuration error:", err)
		return
	}
	display = ssd1306.NewI2C(i2c)
	display.Configure(ssd1306.Config{
		Width:    128,
		Height:   64,
		Address:  0x3C, //might need to chnage
		VccState: ssd1306.SWITCHCAPVCC,
	})
	displayInitialised = true

	display.ClearDisplay()

}
func fillWhite() {
	if !displayInitialised {
		return
	}
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	display.FillRectangle(0, 0, 128, 64, white)
	for x := int16(0); x < 128; x++ {
		display.SetPixel(x, 0, white)
		display.SetPixel(x, 63, white)
	}
	for y := int16(0); y < 64; y++ {
		display.SetPixel(0, y, white)
		display.SetPixel(127, y, white)
	}
	display.Display()
	//println("displaying finished")
}

func displayLoop() {
	// machine.AssignCore(1)

	if !displayInitialised {
		return
	}

	//this is a goroutine to manage the display. its tasks are to get state details from the encoders struct and display it, as well as settings and various other things.
	//detials are read only from

	for {
		time.Sleep(200 * time.Millisecond) //update every 100ms
		settingsMutex.RLock()
		currentSettings = settings
		copyCurrentSettingIndex = currentSettingIndex
		currentSettingOpen = settingsOpen

		settingsMutex.RUnlock()

		encodersMutex.RLock()
		//TODO: clean this up; at the moment every single routine (display, input, midi), copies the entire encoders struct. a bit wasteful, but we can afford the RAM and CPU for it
		lastEncodersDisplay = currentEncodersDisplay
		currentEncodersDisplay = encoders

		lastChangedEncoderMutex.RLock()
		changedEncoder := lastChangedEncoder
		changedEncoderTime := lastChangedEncoderTime

		var changedEncoderState Encoder
		if changedEncoder >= 0 && changedEncoder < len(encoders) {
			changedEncoderState = encoders[changedEncoder]
		}
		lastChangedEncoderMutex.RUnlock()
		encodersMutex.RUnlock()

		// println("display loop finished checking")

		if currentSettingOpen {
			display.ClearDisplay()
			tinyfont.WriteLine(display, &freemono.Regular9pt7b, 0, 10, settingsDescriptions[copyCurrentSettingIndex].name, color.RGBA{255, 255, 255, 255})
			tinyfont.WriteLine(display, &freemono.Regular9pt7b, 0, 30, settingsDescriptions[copyCurrentSettingIndex].optionNames[currentSettings.Options[copyCurrentSettingIndex]], color.RGBA{255, 255, 255, 255})
			display.FillRectangle(0, 48, 128, 10, color.RGBA{255, 255, 255, 255})
			segments := len(settingsDescriptions[copyCurrentSettingIndex].optionNames)
			segmentWidth := 128 / segments
			display.FillRectangle(int16(segmentWidth*int(currentSettings.Options[copyCurrentSettingIndex])), 49, int16(segmentWidth), 8, color.RGBA{0, 0, 0, 255})
			display.Display()
		} else if currentSettings.Options[3] == displayModeChange {

			if changedEncoder >= 0 && changedEncoder < len(encoders) {

				if lastDisplayedEncoder != changedEncoderState {
					// display.ClearDisplay()
					display.ClearDisplay()
					tinyfont.WriteLine(display, &freemono.Regular12pt7b, 0, 25, "E"+strconv.Itoa(changedEncoder+1), color.RGBA{255, 255, 255, 255})
					tinyfont.WriteLine(display, &freemono.Regular12pt7b, 64, 25, strconv.Itoa(changedEncoderState.Position), color.RGBA{255, 255, 255, 255})
					display.FillRectangle(0, 48, 128, 10, color.RGBA{255, 255, 255, 255})
					barWidth := int16(changedEncoderState.Position)
					if barWidth == 127 {
						barWidth = 126 //just so that we get a nice white margin at the edge otherwise it just reaches the edge of the screen
					}
					display.FillRectangle(1, 49, barWidth, 8, color.RGBA{0, 0, 0, 255})
					lastDisplayedEncoder = changedEncoderState
					display.Display()

				}
				//println("displaying encoder", changedEncoder+1, "position", changedEncoderState.Position)
			}
		} else if currentSettings.Options[3] == displayModeAll {
			if currentEncodersDisplay != lastEncodersDisplay {
				renderDisplayAll()
			}
		} else if currentSettings.Options[3] == displayModeHybrid {
			if time.Since(changedEncoderTime) < 2*time.Second {
				//render single encoder
				if changedEncoder >= 0 && changedEncoder < len(encoders) {
					display.ClearDisplay()
					tinyfont.WriteLine(display, &freemono.Regular12pt7b, 0, 25, "E"+strconv.Itoa(changedEncoder+1), color.RGBA{255, 255, 255, 255})
					tinyfont.WriteLine(display, &freemono.Regular12pt7b, 64, 25, strconv.Itoa(changedEncoderState.Position), color.RGBA{255, 255, 255, 255})
					display.FillRectangle(0, 48, 128, 10, color.RGBA{255, 255, 255, 255})
					barWidth := int16(changedEncoderState.Position)
					if barWidth == 127 {
						barWidth = 126 //just so that we get a nice white margin at the edge otherwise it just reaches the edge of the screen
					}
					display.FillRectangle(1, 49, barWidth, 8, color.RGBA{0, 0, 0, 255})
					display.Display()
				}
			} else {
				renderDisplayAll()
			}
		}
	}
}

func renderDisplayAll() {
	//println("rendering all encoders")
	display.ClearDisplay()
	display.FillRectangle(0, 0, 128, 64, color.RGBA{255, 255, 255, 255})
	display.FillRectangle(1, 1, 30, 30, color.RGBA{0, 0, 0, 255})
	display.FillRectangle(33, 1, 30, 30, color.RGBA{0, 0, 0, 255})
	display.FillRectangle(65, 1, 30, 30, color.RGBA{0, 0, 0, 255})
	display.FillRectangle(97, 1, 30, 30, color.RGBA{0, 0, 0, 255})

	display.FillRectangle(1, 33, 30, 30, color.RGBA{0, 0, 0, 255})
	display.FillRectangle(33, 33, 30, 30, color.RGBA{0, 0, 0, 255})
	display.FillRectangle(65, 33, 30, 30, color.RGBA{0, 0, 0, 255})
	display.FillRectangle(97, 33, 30, 30, color.RGBA{0, 0, 0, 255})

	tinyfont.WriteLine(display, &freemono.Regular9pt7b, int16(16-(len(strconv.Itoa(currentEncodersDisplay[0].Position)))*6), 20, strconv.Itoa(currentEncodersDisplay[0].Position), color.RGBA{255, 255, 255, 255})
	tinyfont.WriteLine(display, &freemono.Regular9pt7b, int16(48-(len(strconv.Itoa(currentEncodersDisplay[1].Position)))*6), 20, strconv.Itoa(currentEncodersDisplay[1].Position), color.RGBA{255, 255, 255, 255})
	tinyfont.WriteLine(display, &freemono.Regular9pt7b, int16(80-(len(strconv.Itoa(currentEncodersDisplay[2].Position)))*6), 20, strconv.Itoa(currentEncodersDisplay[2].Position), color.RGBA{255, 255, 255, 255})
	tinyfont.WriteLine(display, &freemono.Regular9pt7b, int16(112-(len(strconv.Itoa(currentEncodersDisplay[3].Position)))*6), 20, strconv.Itoa(currentEncodersDisplay[3].Position), color.RGBA{255, 255, 255, 255})

	tinyfont.WriteLine(display, &freemono.Regular9pt7b, int16(16-(len(strconv.Itoa(currentEncodersDisplay[4].Position)))*6), 52, strconv.Itoa(currentEncodersDisplay[4].Position), color.RGBA{255, 255, 255, 255})
	tinyfont.WriteLine(display, &freemono.Regular9pt7b, int16(48-(len(strconv.Itoa(currentEncodersDisplay[5].Position)))*6), 52, strconv.Itoa(currentEncodersDisplay[5].Position), color.RGBA{255, 255, 255, 255})
	tinyfont.WriteLine(display, &freemono.Regular9pt7b, int16(80-(len(strconv.Itoa(currentEncodersDisplay[6].Position)))*6), 52, strconv.Itoa(currentEncodersDisplay[6].Position), color.RGBA{255, 255, 255, 255})
	tinyfont.WriteLine(display, &freemono.Regular9pt7b, int16(112-(len(strconv.Itoa(currentEncodersDisplay[7].Position)))*6), 52, strconv.Itoa(currentEncodersDisplay[7].Position), color.RGBA{255, 255, 255, 255})

	display.Display()

}
