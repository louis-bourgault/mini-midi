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
	//println("getting settings from flash")
	var newSettings Settings
	size := binary.Size(newSettings)
	buf := make([]byte, size)
	//println("size of settings struct:", size)
	//println("flash size:", machine.Flash.Size())
	//println("erase size:", machine.Flash.EraseBlockSize())
	eraseSize := machine.Flash.EraseBlockSize()
	targetAddr := machine.Flash.Size() - eraseSize

	if _, err := machine.Flash.ReadAt(buf, targetAddr); err != nil {
		//println("Error reading settings from flash:", err)
		return
	}
	//println("read settings from flash:", buf)

	reader := bytes.NewReader(buf)
	if err := binary.Read(reader, binary.LittleEndian, &newSettings); err != nil {
		//println("Error reading settings from flash:", err)
		return
	}

	if newSettings.MagicNumber != magicNumber {
		//println("No valid settings found in flash, using defaults")
		settings = defaultSettings
		saveSettings()
	} else {
		//println("Valid settings found in flash, loading")
		settings = newSettings
		//fmt.Printf("loaded settings: %+v\n", settings.Options)
		//println(" magic number:", settings.MagicNumber)
	}

}

func saveSettings() {
	//println("saving settings to flash")
	settingsMutex.Lock()
	defer settingsMutex.Unlock()
	//println("we have the mutex, saving settings")
	//fmt.Printf("settings to save: %+v\n", settings.Options)
	buf := new(bytes.Buffer)
	// //println("settings to save:", settings)
	if err := binary.Write(buf, binary.LittleEndian, settings); err != nil {
		//println("Error writing settings to buffer:", err)
		return
	}
	//println("wrote settings to buffer:", buf.Bytes())

	eraseSize := machine.Flash.EraseBlockSize()
	targetAddr := machine.Flash.Size() - eraseSize
	targetBlock := targetAddr / eraseSize

	//println("erasing flash block at address:", targetAddr)
	//println("flash size:", machine.Flash.Size())
	//println("erase size:", eraseSize)

	if err := machine.Flash.EraseBlocks(targetBlock, 1); err != nil {
		//println("Error erasing flash block:", err)
		return
	}
	//println("erased flash block")
	if _, err := machine.Flash.WriteAt(buf.Bytes(), targetAddr); err != nil {
		//println("Error writing settings to flash:", err)
		return
	}
	//println("wrote settings to flash")
}

type Settings struct {
	MagicNumber uint32
	Options     [4]uint8
}

var defaultSettings = Settings{
	MagicNumber: magicNumber,
	Options:     [4]uint8{0, 0, 0, 0},
}

type settingInfo struct {
	name        string
	optionNames []string
}

var settingsDescriptions = []settingInfo{
	{"Channel", []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16"}},
	{"Step Size", []string{"1", "2", "3", "4", "5", "6", "7", "8"}},
	{"Init. Value", []string{"1", "64", "127"}},
	{"Display", []string{"Change", "Show All", "Hybrid"}},
}

func advanceSettingIndex() {
	settingsMutex.Lock()
	defer settingsMutex.Unlock()
	settings.Options[currentSettingIndex]++
	if settings.Options[currentSettingIndex] >= uint8(len(settingsDescriptions[currentSettingIndex].optionNames)) {
		settings.Options[currentSettingIndex] = 0
	}
}

func previousSettingIndex() {
	settingsMutex.Lock()
	defer settingsMutex.Unlock()
	settings.Options[currentSettingIndex]--
	if settings.Options[currentSettingIndex] < 0 || settings.Options[currentSettingIndex] > 250 {
		settings.Options[currentSettingIndex] = uint8(len(settingsDescriptions[currentSettingIndex].optionNames) - 1)
	}
}

func nextSetting() {
	//println("next setting")
	settingsMutex.Lock()
	shouldSave := false
	if currentSettingIndex == len(settingsDescriptions)-1 {
		//we've finished, close the settings menu
		//println("finished settings, closing menu")
		settingsOpen = false
		currentSettingIndex = 0
		shouldSave = true
	} else {
		currentSettingIndex++
	}
	settingsMutex.Unlock()

	if shouldSave {
		saveSettings()
	}
}
