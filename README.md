# Carbon Red

**English** · [Русский](README.ru.md)

A free home screen for Android head units in a strict black and red style that suits VAG interiors. It can also show your map on a digital instrument cluster, while CarPlay stays on the head unit.

**[Download carbon-red.apk](https://github.com/MartinAbramov/carbon-red/raw/main/carbon-red.apk)** · version 3.4 · Android 7.0 or newer

[![Support on Boosty](.github/donate-en.svg)](https://boosty.to/martinabr/donate)

![Menu](screenshots/en-1-menu.png)

| Dash | Look |
|---|---|
| ![Dash](screenshots/en-2-dash.png) | ![Look](screenshots/en-4-look.png) |

## What it does

- Large tiles for CarPlay, navigation, radio, music, phone and other apps. Hold a tile to give it another app.
- A dash page with GPS speed, heading, altitude and the current track.
- Four accent colours: red, blue, amber and white.
- English and Russian, with a guide inside the app.
- Your factory launcher stays installed, and you can go back to it at any time.

## Map on the cluster

![The head unit and the cluster in the car](photos/cabin.jpg)

| Map between the dials | Map across the cluster |
|---|---|
| ![Map between the dials](photos/dials.jpg) | ![Map across the cluster](photos/full-map.jpg) |

![Choosing what to show](screenshots/en-6-frame.png)

You choose a part of the head unit's screen with a frame, and the app sends it to the cluster over AirPlay. The map can come from CarPlay, Android Auto or any navigation app.

**You need**

- a digital instrument cluster with AirPlay in its own menu (it won't work without it);
- the phone connected to the head unit by cable, because the head unit's Wi-Fi is busy with the cluster.

**First start**

1. Turn on AirPlay on the cluster.
2. Connect the head unit to the cluster's Wi-Fi.
3. In Carbon Red open **Look → Cluster screen** and allow the button on the map.
4. Tap **Start** and allow screen capture.
5. Open your map, hold the red dot, set the frame and tap **Done**.

Set it up only while parked.

**New and still being tested:** a frame of any shape, up to three views, automatic start, and the reversing camera on the cluster. The camera works only on head units based on the WITS platform. The picture on the cluster is delayed, so rely on your mirrors and the head unit's screen when reversing.

## Installation

1. Download `carbon-red.apk` on the head unit, or copy it from a USB stick.
2. Open the file and allow installation from this source.
3. To use it as the home screen, choose **Look → Home screen**.

SHA-256 of `carbon-red.apk`: `6c06abcd554b3fa667ef5729101ab44033f4b52849a3cbbd966e862c52f273fa`

## Tested on

| Head unit | Cluster | Launcher | Map on the cluster |
|---|---|---|---|
| Eonon VWX6S, Android 13 | Aftermarket digital cluster with AirPlay, VW Jetta 6 | Works | Works |

Head units differ, so it may not work on yours. If you try it, open an [issue](https://github.com/MartinAbramov/carbon-red/issues) and say which head unit and cluster you have.

## Support the project

The app is free. If you like it, you can [leave a tip on Boosty](https://boosty.to/martinabr/donate). It accepts Russian and foreign cards.

## Privacy

The screen picture goes only to the AirPlay cluster on the same Wi-Fi. The app has no ads or analytics and doesn't collect data.

## Licences

The program that sends the picture (folder [`sender`](sender)) is based on [doubletake](https://github.com/omarroth/doubletake) and is under [LGPL-3.0](sender/LICENSE) and [GPL-3.0](sender/COPYING.GPL). Its full source and build steps are in that folder. Font: Onest, [SIL Open Font License](OFL-Onest.txt).

Written with the help of AI (Claude). Not affiliated with Volkswagen, Apple, Google or Eonon.
