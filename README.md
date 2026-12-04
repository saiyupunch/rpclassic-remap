# Retroid Pocket Classic 6 Button Remap

Magisk modules that remap the buttons on the **Retroid Pocket Classic (6-button)**.

- **C → R3, Z → L3**
- **L1 ⇄ L2, R1 ⇄ R2**

Website: **https://saiyupunch.github.io/rpclassic-remap/**

## Why this remap

- **C → R3, Z → L3:** R3 and L3 pick a random game in [ES-DE](https://es-de.org), so the spare C and Z buttons get a real job.
- **R1 ⇄ R2 (and L1 ⇄ L2):** **slot.**'s fast-forward and rewind hotkeys are fixed to R2 and L2 and can't be remapped in the app, so the swap moves them onto the R1 and L1 buttons.

> **Requires root (Magisk).** Built and tested on the 6-button Classic only (built-in controller `2022:3002`). Use at your own risk.

## Pick a version

**Most people should pick v3.1.** Pick v2.1 if you'd rather avoid a background program and don't need analog L2/R2.

Both versions use the same module ID, so installing one replaces the other. Install only one.

| | **v2.1: Key layout** | **v3.1: Remap helper** |
|---|---|---|
| C / Z | R3 / L3 | R3 / L3 |
| L1 / R1 | L2 / R2 **(digital only)** | L2 / R2 **(digital + full analog)** |
| L2 / R2 | L1 / R1 | L1 / R1 |
| How it works | Swaps in a replacement key layout (`.kl`) file | Background program creates a virtual controller |
| Download | [RPClassic_Remap_v2.1.zip](downloads/RPClassic_Remap_v2.1.zip) | [RPClassic_Remap_v3.1.zip](downloads/RPClassic_Remap_v3.1.zip) |

### v2.1: Key layout

**Pros**
- Simple: no background process, nothing to crash
- Only one controller shows up in Android
- Works in every app, including gamepad testers

**Cons**
- **No analog L2/R2.** The new L2/R2 (your physical L1/R1) send only a button press. Emulators that bind triggers as analog by default (for example Dolphin and the PS2 emulators) need L2/R2 rebound as buttons.

### v3.1: Remap helper

**Pros**
- New L2/R2 send **both** the button press **and** a full analog trigger value, exactly like stock L2/R2
- Can be paused or resumed from the Magisk **Action** button with no reboot
- Fails safe: if the helper stops, the original controller and layout come back straight away
- The original controller is hidden while the helper runs, so apps see only one controller, **"Retroid Pocket Classic Remap"**, and gamepad testers work

**Cons**
- Experimental: relies on a background program started at boot
- Emulators may need rebinding once, because the remapped controller is a new device to them

## Extra: Hide navigation bar

A separate module that hides the 3-button navigation bar in **every** app, not just fullscreen ones, so apps get the whole screen. The Classic has physical Home and Back buttons, so you don't need the on-screen ones. It can be installed alongside either remap version.

- **Download:** [RPClassic_HideNav_v2.zip](downloads/RPClassic_HideNav_v2.zip)
- **How it works:** a small overlay app sets the navigation bar's size to 0 (`navigation_bar_height`, `_width` and the related frame sizes).
- **Toggle:** tap the module's **Action** button in Magisk to show or hide the bar instantly, with no reboot.
- **Log:** `adb shell su -c "cat /data/local/tmp/hidenav.log"`

## Install

1. Download the zip for the version you want.
2. Open Magisk, go to **Modules**, tap **Install from storage** and pick the zip.
3. Reboot.

**To undo:** remove the module in Magisk and reboot. On v3.1 you can also tap **Action** to pause it instantly.

**v3.1 log:** `adb shell su -c "cat /data/local/tmp/rpremap.log"`

## Checksums (SHA-256)

```
63366bbf154292fa9f70315f8434c1b5df4178be73a5af46f9c735f40c6909a5  RPClassic_Remap_v2.1.zip
8701df4506a53219c750f9971c9ef07b9a50ae79a9d98139a09d330e7c82bb04  RPClassic_Remap_v3.1.zip
118bd4febe9d44d962d52d721d0622d0978b512f397ccba02672ea87321551a9  RPClassic_HideNav_v2.zip
```

## Source

- [`src/v2.1-keylayout`](src/v2.1-keylayout): the install script copies the device's `Generic.kl`, rewrites the button lines and saves the result as `Vendor_2022_Product_3002.kl`.
- [`src/v3-helper`](src/v3-helper): the Go source for the helper (`main.go`) and the Magisk scripts. The helper takes exclusive control of the built-in controller, hides its `/dev/input` entry from Android, and sends the remapped buttons through a virtual controller. The entry is restored on pause, exit or crash. To build it: `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o rpremap .`

- [`src/hidenav`](src/hidenav): `mkoverlay.py` builds the overlay app with plain Python, with no Android SDK needed. Sign the output with your own key (for example with `jarsigner`). `verify.py` prints its contents.

Inspired by [HomePlus_Mod_Dev](https://github.com/acatone-git/HomePlus_Mod_Dev).
