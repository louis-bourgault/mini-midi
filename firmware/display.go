package main

import (
	"image/color"
	"machine"

	"tinygo.org/x/drivers/ssd1306"
)

var display *ssd1306.Device
var displayInitialised bool = false

func initDisplay() {
	i2c := machine.I2C0
	err := i2c.Configure(machine.I2CConfig{
		Frequency: 40 * machine.KHz,
		SDA:       machine.GP4,
		SCL:       machine.GP5, //check these
	})
	if err != nil {
		println("I2C configuration error:", err)
		return
	}
	display = ssd1306.NewI2C(i2c)
	display.Configure(ssd1306.Config{
		Width:   128,
		Height:  64,
		Address: 0x3C, //might need to chnage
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
