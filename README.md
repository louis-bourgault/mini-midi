# mini-midi
a little control panel for ableton with ec11 encoders and an OLED screen, driven by a Pi Pico

## Components
| Name | Approx Price (USD) |
| ---- | --------------|
| EC11 Encoder x8 | $5 | 
| 0.96" OLED panel | $3 |
| Pi Pico knockoff board | $3 |
| PCB (Aivon promotional price) | $1 |

These are pretty vague prices, mostly because of the fact that Aliexpress pricing is confusing and adds random coupons for no reason.

There's also a 3d printed case, designed in Fusion 360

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

## Gallery
![The soldered board](/img/soldered.jpeg)
This is the board before being placed in the case, with all the parts soldered on. Note that the Pico is not visible, although you can see solder blobs from its pin headers poking up underneath the screen. This is to save space on the board. The USB C connector is underneath.