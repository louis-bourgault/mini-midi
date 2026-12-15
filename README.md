![Finished Product](/img/diagonalfinished.jpg)

# mini-midi
a little control panel for ableton with ec11 encoders and an OLED screen, driven by a Pi Pico

![Hackatime Badge](https://hackatime-badge.hackclub.com/U09DCJM36E8/mini-midi)
[![View on KiCanvas](https://hack.club/pcb-badge)](https://kicanvas.org/?repo=https%3A%2F%2Fgithub.com%2Flouis-bourgault%2Fmini-midi%2Ftree%2Fmain%2Fhardware)


## Components
| Name | Approx Price (USD) |
| ---- | --------------|
| EC11 Encoder x8 | $5 | 
| 0.96" OLED panel | $3 |
| Pi Pico knockoff board | $3 |
| PCB (Aivon promotional price) | $1 |

These are pretty vague prices, mostly because of the fact that Aliexpress pricing is confusing and adds random coupons for no reason.

There's also a 3d printed case, designed in Fusion 360

## Features
8 rotary encoders with push buttons, all mappable in MIDI-using apps like Ableton.

Settings panel - open settings by pressing encoders 1 and 5 and holding them for 5 seconds (note that this WILL send midi presses, be sure to unbind these buttons in your DAW before you do that).

To navigate through settings, use encoder 1. To navigate between options for a setting, turn the encoder, and to advance to the next setting press it down.

Settings that can be changed:
- MIDI channel - 1 through 16
- step size for one pulse of the encoder - 1 through 8
- starting position for encoder values on reboot - 1, 64 or 127
- display mode. There are 3 display modes: 
  - Change shows the state of the last changed encoder, 
  - All shows a grid of all encoder values at all times, and 
  - Hybrid shows Change mode for a short delay after the last encoder has been changed before going back to All.

Settings persist in flash storage over reboots, and auto initialise. They will be saved to flash when you exit the settings panel; that is, when you press next on the last setting

## Project structure
- `/case` - the 3d print files (stl, step and f3d)
- `/firmware` - code (TODO)
- `/hardware` - the KiCad files for the PCB
- `/hardware/production` - Gerbers and drill files
- `/img` - images referenced in this README

## Assembly Instructions
- 3d print the case
- solder all the ec11 encoders on the top side of the board, in their sockets (relatively self explanatory where they go)
- solder the Pico, using standoffs, underneath the board, with the USB C port facing to the left of the board
- finally, solder the screen to the top side of the board on the opposite side to the pico

I'm not sure whether the board has some problems, my solder joints are bad, or I burnt something by overheating it with a hot iron, but one of my pins wasn't registering on the pico.

I would highly reccomend you check all of the joints on the Pico board with a multimeter **BEFORE** you solder the screen, as it makes it impossible to access some of the joints. Because I didn't do this, I had to solder a bodge wire going from one of the encoders to the Pico pin for it, bypassing the PCB. It's fine, but doesn't look great.

## Firmware
This project uses TinyGo, a version of Go made for embedded systems with constrained resources. It uses the exact same syntax as go, but with a different compiler, which you'll have to install for your operating system (it's on homebrew if you're on mac, on linux check your package manager and on windows there's an installer).

To build and flash (assuming tinygo is on your PATH):

```zsh
cd firmware
tinygo flash -target=pico .
```

Logging output will come through over serial on the USB connection, and can be monitored through the VS Code Serial Monitor. The port will depend on your computer and where you plugged the cable in.

Another thing that I ran into is that VS Code Intellisense can get a bit annoyed with tinygo specific imports and functions like `machine` for GPIOs. Install the Tinygo extention from the marketplace, and then on the bottom toolbar of the editor click on Tinygo and set the target board to Pico. It writes some stuff to your `.vscode/settings.json` to make the Go language server behave nicely

## Demo Video
[![Demo Video](/img/videothumb.png)](https://youtu.be/9-Bpv_dymTo)
A [demo video](https://youtu.be/9-Bpv_dymTo) showing using the board working. It covers changing settings, basic use, connecting to Ableton over MIDI and assigning actions in MIDI assign mode, and both All and Change views on the display.

Video was taken before case was 3d printed

## Gallery

![The soldered board](/img/soldered.jpeg)
This is the board before being placed in the case, with all the parts soldered on. Note that the Pico is not visible, although you can see solder blobs from its pin headers poking up underneath the screen. This is to save space on the board. The USB C connector is underneath.

![The PCB](/img/mini-midi.png)

![The Schematic](/img/schematic.png)

## AI Disclosure
Minimal AI was used in the design of this system. Hardware design was entirely without AI, and for software AI was used minimally for debugging input handling with the EC11 encoder protocol and fixing race conditions/crashes. 