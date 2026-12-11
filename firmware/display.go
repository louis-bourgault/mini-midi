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

func initDisplay() {

	i2c := machine.I2C0
	err := i2c.Configure(machine.I2CConfig{
		Frequency: 400 * machine.KHz,
		SDA:       machine.GP4,
		SCL:       machine.GP5, //check these
	})
	if err != nil {
		println("I2C configuration error:", err)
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
	println("displaying finished")
}

func displayLoop() {
	machine.AssignCore(1)

	if !displayInitialised {
		return
	}
	//this is a goroutine to manage the display. its tasks are to get state details from the encoders struct and display it, as well as settings and various other things.
	//detials are read only from

	for {
		time.Sleep(200 * time.Millisecond) //update every 100ms

		encodersMutex.RLock()
		lastChangedEncoderMutex.RLock()
		changedEncoder := lastChangedEncoder
		position := 0
		if changedEncoder >= 0 && changedEncoder < len(encoders) {
			position = encoders[changedEncoder].Position
		}
		lastChangedEncoderMutex.RUnlock()
		encodersMutex.RUnlock()

		// println("display loop finished checking")

		if settingsOpen {
			display.ClearDisplay()
			tinyfont.WriteLine(display, &freemono.Regular12pt7b, 0, 25, "Settings", color.RGBA{255, 255, 255, 255})
			display.Display()
		} else {

			if changedEncoder >= 0 && changedEncoder < len(encoders) {
				if lastDisplayedEncoder != encoders[changedEncoder] {
					// display.ClearDisplay()
					display.ClearDisplay()
					tinyfont.WriteLine(display, &freemono.Regular12pt7b, 0, 25, "E"+strconv.Itoa(changedEncoder+1), color.RGBA{255, 255, 255, 255})
					tinyfont.WriteLine(display, &freemono.Regular12pt7b, 64, 25, strconv.Itoa(position), color.RGBA{255, 255, 255, 255})
					display.FillRectangle(0, 48, 128, 10, color.RGBA{255, 255, 255, 255})
					barWidth := int16(position) * 64 / 127
					display.FillRectangle(1, 49, barWidth, 8, color.RGBA{0, 0, 0, 255})
					lastDisplayedEncoder = encoders[changedEncoder]
					display.Display()

				}
				// println("displaying encoder", changedEncoder+1, "position", position)
			} else {
				// display.ClearDisplay()
				// display.Display()
				// tinyfont.WriteLine(display, &tinyfont.TomThumb, 0, 10, "No encoder changed", color.RGBA{255, 255, 255, 255})
				// println("displaying no encoder changed")
			}
		}
	}
}
