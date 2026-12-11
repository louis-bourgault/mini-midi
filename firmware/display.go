package main

import (
	"image/color"
	"machine"
	"strconv"
	"time"

	"tinygo.org/x/drivers/ssd1306"
	"tinygo.org/x/tinyfont"
)

var display *ssd1306.Device
var displayInitialised bool = false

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
		time.Sleep(100 * time.Millisecond) //update every 100ms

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

		if changedEncoder >= 0 && changedEncoder < len(encoders) {
			display.ClearDisplay()
			tinyfont.WriteLine(display, &tinyfont.TomThumb, 0, 10, "Encoder "+strconv.Itoa(changedEncoder+1), color.RGBA{255, 255, 255, 255})
			tinyfont.WriteLine(display, &tinyfont.TomThumb, 0, 20, "Position: "+strconv.Itoa(position), color.RGBA{255, 255, 255, 255})
			// println("displaying encoder", changedEncoder+1, "position", position)
		} else {
			display.ClearDisplay()
			tinyfont.WriteLine(display, &tinyfont.TomThumb, 0, 10, "No encoder changed", color.RGBA{255, 255, 255, 255})
			// println("displaying no encoder changed")
		}
		display.Display()
	}
}
