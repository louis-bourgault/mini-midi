package main

import (
	"bytes"
	"encoding/binary"
	"machine"
)

const (
	displayModeChange = iota
	displayModeAll
	displayModeHybrid
)

const (
	initialValue1 = iota
	initialValue64
	initialValue127
)

var settings Settings
var settingsOpen bool = false
var currentSettingIndex int = 0

var magicNumber uint32 = 2947125903 //just a random uint32

func getSettings() {
	var newSettings Settings
	size := binary.Size(newSettings)
	buf := make([]byte, size)

	eraseSize := machine.Flash.EraseBlockSize()
	targetAddr := machine.Flash.Size() - eraseSize

	if _, err := machine.Flash.ReadAt(buf, targetAddr); err != nil {
		println("Error reading settings from flash:", err)
		return
	}

	reader := bytes.NewReader(buf)
	if err := binary.Read(reader, binary.LittleEndian, &newSettings); err != nil {
		println("Error reading settings from flash:", err)
		return
	}

	if newSettings.magicNumber != magicNumber {
		println("No valid settings found in flash, using defaults")
		settings.magicNumber = magicNumber
		settings.options[0] = 0 //default midi channel 1
		settings.options[1] = 0 //default step size 1
		settings.options[2] = 0 //default initial value 1
		settings.options[3] = 0 //default display mode change only
		saveSettings()
	} else {
		println("Valid settings found in flash, loading")
		settings = newSettings
	}

}

func saveSettings() {
	buf := new(bytes.Buffer)
	if err := binary.Write(buf, binary.LittleEndian, settings); err != nil {
		println("Error writing settings to buffer:", err)
		return
	}

	eraseSize := machine.Flash.EraseBlockSize()
	targetAddr := machine.Flash.Size() - eraseSize

	if err := machine.Flash.EraseBlocks(targetAddr, 1); err != nil {
		println("Error erasing flash block:", err)
		return
	}

	if _, err := machine.Flash.WriteAt(buf.Bytes(), targetAddr); err != nil {
		println("Error writing settings to flash:", err)
		return
	}
}

type Settings struct {
	magicNumber uint32
	options     [4]uint8
}

type settingInfo struct {
	name        string
	optionNames []string
}

var settingsDescriptions = []settingInfo{
	{"MIDI Channel", []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16"}},
	{"Step Size", []string{"1", "2", "4", "8", "16"}},
	{"Initial Value", []string{"1", "64", "127"}},
	{"Display Mode", []string{"Change Only", "All Encoders", "Hybrid"}},
}

func advanceSettingIndex() {
	currentSettingIndex++
	if currentSettingIndex >= len(settingsDescriptions) {
		currentSettingIndex = 0
	}
	println("advancing setting index to", currentSettingIndex, ":", settingsDescriptions[currentSettingIndex].name)
}

func previousSettingIndex() {
	currentSettingIndex--
	if currentSettingIndex < 0 {
		currentSettingIndex = len(settingsDescriptions) - 1
	}
}

func nextSetting() {
	if currentSettingIndex == len(settingsDescriptions)-1 {
		//we've finished, close the settings menu
		settingsOpen = false
		currentSettingIndex = 0
		println("settings menu closed, saving settings")
		// saveSettings()
	} else {
		currentSettingIndex++
		println("advancing setting index to", currentSettingIndex, ":", settingsDescriptions[currentSettingIndex].name)
	}
}
