package main

import (
	"bytes"
	"encoding/binary"
	"machine"
	"sync"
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
var settingsMutex = sync.RWMutex{}
var settingsOpen bool = false

// current settings index is the index of the one thats being changed, for example currently changing midi channel/step size etc
var currentSettingIndex int = 0

var magicNumber uint32 = 0xDEADBEEF

func getSettings() {
	//dont need the mutex since this runs before anything else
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
		settings = defaultSettings
		saveSettings()
	} else {
		println("Valid settings found in flash, loading")
		settings = newSettings
	}

}

func saveSettings() {
	settingsMutex.Lock()
	defer settingsMutex.Unlock()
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

var defaultSettings = Settings{
	magicNumber: magicNumber,
	options:     [4]uint8{0, 0, 0, 0},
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
	settingsMutex.Lock()
	defer settingsMutex.Unlock()
	settings.options[currentSettingIndex]++
	if settings.options[currentSettingIndex] >= uint8(len(settingsDescriptions[currentSettingIndex].optionNames)) {
		settings.options[currentSettingIndex] = 0
	}
}

func previousSettingIndex() {
	settingsMutex.Lock()
	defer settingsMutex.Unlock()
	settings.options[currentSettingIndex]--
	if settings.options[currentSettingIndex] < 0 || settings.options[currentSettingIndex] > 250 {
		settings.options[currentSettingIndex] = uint8(len(settingsDescriptions[currentSettingIndex].optionNames) - 1)
	}
}

func nextSetting() {
	settingsMutex.Lock()
	defer settingsMutex.Unlock()
	if currentSettingIndex == len(settingsDescriptions)-1 {
		//we've finished, close the settings menu
		settingsOpen = false
		currentSettingIndex = 0
		// saveSettings()
	} else {
		currentSettingIndex++
	}
}
