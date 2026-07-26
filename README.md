# WiFi CSI Sensing

The motivation to create this project came after watching a TikTok video of a similar project and subsequently delving deeper into the idea.

Seeing movement in a room using nothing but WiFi. No camera, no PIR sensor, no
wearable. Two ESP32-C3 boards keep a radio link between them, and a body moving
through that link bends the signal in a way you can measure.

![Live dashboard](docs/dashboard.png)

## How it works

Every WiFi packet starts with training symbols the receiver uses to figure out
what the channel did to the signal. That measurement is Channel State
Information. For each OFDM subcarrier you get a complex number: its magnitude
says how much that particular frequency was attenuated, its angle says how much
the phase shifted.

Radio waves at 2.4 GHz bounce off walls and furniture, and a human body both
reflects and absorbs them. The receiver adds up everything that reaches it,
direct path and echoes together. Move through the room and the echoes arrive
with different delays, so the sum changes and the amplitudes start to wobble.
That wobble is the whole trick.

The nice part is that different frequencies react differently. One subcarrier
may sit in a dead spot while its neighbour swings hard, so watching two hundred
of them at once gives movement very little room to hide.

## Setup

Two ESP32-C3 SuperMini boards. One broadcasts 100 packets per second over
ESP-NOW, the other receives them, extracts CSI and prints it over USB. No router
and no internet involved, the boards talk to each other directly on a fixed
channel. The receiver hangs off a laptop, the sender runs from a power bank and
can sit anywhere in the room.

![Boards and the live waterfall](docs/setup.jpg)

The vertical streaks on the waterfall in that photo are a hand passing between
the two boards.

## What is working

The full path runs end to end: board, USB, parser, WebSocket, browser.

Numbers from an actual session:

| | |
|---|---|
| Subcarriers per frame | 192 |
| Frames arriving | around 66 per second |
| Link | HT40, RSSI near -60 dBm |
| Frames parsed from a 200 line capture | 199 |

The 192 values are not one flat block. The first 64 come from the legacy
preamble at 20 MHz, the remaining 128 from the HT preamble across the full
40 MHz, which is why the chart shows two very different amplitude levels.
26 of them are always zero: OFDM keeps guard bands at the edges of the channel
and leaves the centre carrier empty, so those slots carry no energy by design.

The dashboard draws two views. The top one is a snapshot of amplitude across
subcarriers. The bottom one is a waterfall where time scrolls to the left, which
turns out to be the better way to notice movement.

## Running it

```
go run ./cmd/server
```

Then open http://localhost:8080.

Source selection lives in `config.yaml`:

```yaml
source: "serial"     # or "synthetic" to run without any hardware
serial:
  port: "COM6"
  baud_rate: 115200
```

The synthetic source generates plausible looking CSI, which is handy for working
on the server or the frontend when the boards are not around.

## Status

Work in progress. Right now the project collects and visualises CSI, it does not
classify anything yet.